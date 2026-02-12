// Package service provides the main service manager for NovaWP.
package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"

	"novawp/internal/config"
	"novawp/internal/database"
	"novawp/internal/hosts"
	"novawp/internal/platform"
	"novawp/internal/ports"
	"novawp/internal/ssl"
	"novawp/pkg/downloader"
)

// ProjectStatus represents the status of all services for a project.
type ProjectStatus struct {
	ProjectName string        `json:"projectName"`
	Nginx       ServiceStatus `json:"nginx"`
	PHP         ServiceStatus `json:"php"`
	MariaDB     ServiceStatus `json:"mariadb"`
	NginxPort   int           `json:"nginxPort"`
	PHPPort     int           `json:"phpPort"`
}

// Manager orchestrates all services for projects.
type Manager struct {
	mu                 sync.RWMutex
	supervisor         *Supervisor
	portManager        *ports.Manager
	dbManager          *database.Manager
	hostsMgr           *hosts.Manager
	dataPath           string
	binaryPath         string
	phpServices        map[string]*PHP // project -> PHP service
	nginxService       *Nginx          // Global Nginx instance
	cloudflaredService *Cloudflared    // Global Cloudflared instance
	mailHogService     *MailHog        // Global MailHog instance
	sslManager         *ssl.Manager    // Global SSL Manager
	configs            map[string]*config.ProjectConfig
}

// NewManager creates a new service manager.
func NewManager(dataPath, binaryPath string) (*Manager, error) {
	supervisor, err := NewSupervisor()
	if err != nil {
		return nil, fmt.Errorf("failed to create supervisor: %w", err)
	}

	mariaDBPath := filepath.Join(binaryPath, "mariadb")
	mariaDBDataPath := filepath.Join(dataPath, "mariadb-data")

	return &Manager{
		supervisor:         supervisor,
		portManager:        ports.NewManager(),
		dbManager:          database.NewManager(mariaDBPath, mariaDBDataPath),
		hostsMgr:           hosts.NewManager(),
		dataPath:           dataPath,
		binaryPath:         binaryPath,
		phpServices:        make(map[string]*PHP),
		nginxService:       nil,
		cloudflaredService: NewCloudflared(binaryPath),
		mailHogService:     NewMailHog(binaryPath),
		sslManager:         ssl.NewManager(filepath.Join(dataPath, "ssl")),
		configs:            make(map[string]*config.ProjectConfig),
	}, nil
}

// Initialize initializes the service manager and starts global services.
func (m *Manager) Initialize() error {
	var err error

	// Cleanup stale processes from previous runs to prevent conflicts
	// We do this best-effort; ignore errors if processes aren't running
	staleProcs := []string{"php-cgi.exe", "nginx.exe", "cloudflared.exe", "mailhog.exe"}
	for _, proc := range staleProcs {
		_ = platform.Manager.KillProcessByName(proc)
	}

	// Initialize global Nginx first (Critical for StartProject to not panic)
	nginxPath := filepath.Join(m.binaryPath, "nginx")
	nginxConfigDir := filepath.Join(m.dataPath, "nginx")
	nginxLogPath := filepath.Join(m.dataPath, "logs", "nginx")

	m.nginxService = NewNginx(nginxPath, nginxConfigDir)
	if e := m.nginxService.GenerateMainConfig(nginxLogPath); e != nil {
		err = fmt.Errorf("failed to generate Nginx config: %w", e)
	} else {
		// Start Nginx immediately
		if e := m.nginxService.Start(); e != nil {
			err = fmt.Errorf("failed to start Nginx: %w", e)
		}
	}

	// Start MailHog
	if e := m.mailHogService.Start(); e != nil {
		// Log but don't fail completely if MailHog fails
		fmt.Printf("Warning: failed to start MailHog: %v\n", e)
	}

	// Initialize SSL (Ensure Root CA)
	if e := m.sslManager.EnsureRootCA(); e != nil {
		fmt.Printf("Warning: failed to ensure Root CA: %v\n", e)
	} else {
		// Try to install Root CA if not trusted (Best effort)
		// Ideally this should be part of the explicit Setup process because it triggers UAC
		if e := m.sslManager.InstallRootCA(); e != nil {
			fmt.Printf("Warning: failed to install Root CA: %v\n", e)
		}
	}

	// Initialize MariaDB
	if e := m.dbManager.Initialize(); e != nil {
		if err == nil {
			err = fmt.Errorf("failed to initialize MariaDB: %w", e)
		}
	} else {
		// Start MariaDB
		if e := m.dbManager.Start(); e != nil {
			if err == nil {
				err = fmt.Errorf("failed to start MariaDB: %w", e)
			}
		}
	}

	return err
}

// StartProject starts all services for a project.
func (m *Manager) StartProject(projectName string, cfg *config.ProjectConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Determine Nginx port (Shared Port Strategy)
	var nginxPort int

	// 1. Check if we already have running projects, reuse their port if possible
	for _, c := range m.configs {
		if c.Nginx.Port > 0 {
			nginxPort = c.Nginx.Port
			break
		}
	}

	// 2. If no existing port, try to allocate a preferred one (80, then 8080)
	if nginxPort == 0 {
		// Try port 80
		p80 := m.portManager.AllocatePort(projectName, "nginx", 80)
		if p80 == 80 {
			nginxPort = 80
		} else {
			// 80 is busy (system or other), try 8080
			m.portManager.ReleaseProjectPorts(projectName) // Release the random one if 80 failed (Alloc returns a random if busy)

			p8080 := m.portManager.AllocatePort(projectName, "nginx", 8080)
			if p8080 == 8080 {
				nginxPort = 8080
			} else {
				// 8080 also busy, use whatever we got (likely random)
				nginxPort = p8080
			}
		}
	}

	// Allocate PHP port (Always unique)
	phpPort := m.portManager.AllocatePort(projectName, "php", cfg.PHP.Port)

	if nginxPort == 0 || phpPort == 0 {
		// Should unlikely happen with new logic, but safety check
		return fmt.Errorf("failed to allocate ports for project %s", projectName)
	}

	// Update config with allocated ports
	cfg.Nginx.Port = nginxPort
	cfg.PHP.Port = phpPort

	// Ensure hosts entry exists
	if err := m.hostsMgr.AddEntry(cfg.Project.Domain); err != nil {
		fmt.Printf("Warning: failed to add hosts entry: %v\n", err)
	}

	// Start PHP service
	phpPath := filepath.Join(m.binaryPath, "php", cfg.PHP.Version)
	phpConfigPath := filepath.Join(m.dataPath, "apps", projectName, ".novawp", "php-fpm.conf")
	phpLogPath := filepath.Join(m.dataPath, "apps", projectName, "logs")

	php := NewPHP(phpPath, phpConfigPath, phpPort, cfg.PHP.Version)
	if err := php.GenerateConfig(phpLogPath); err != nil {
		return fmt.Errorf("failed to generate PHP config: %w", err)
	}

	if err := php.Start(); err != nil {
		return fmt.Errorf("failed to start PHP: %w", err)
	}

	m.phpServices[projectName] = php

	// Generate SSL Certificate for the domain
	certPath, keyPath, err := m.sslManager.GenerateCert(cfg.Project.Domain)
	if err != nil {
		fmt.Printf("Warning: failed to generate SSL cert for %s: %v\n", cfg.Project.Domain, err)
		// Fallback to empty strings (Nginx will fail if template uses them, need to handle in template)
	}

	// Generate Nginx site config
	documentRoot := filepath.Join(m.dataPath, "apps", projectName, "www")
	nginxLogPath := filepath.Join(m.dataPath, "apps", projectName, "logs")

	if err := m.nginxService.GenerateSiteConfig(
		projectName,
		cfg.Project.Domain,
		documentRoot,
		nginxLogPath,
		nginxPort, // Use the shared nginx port
		phpPort,
		certPath,
		keyPath,
	); err != nil {
		php.Stop()
		return fmt.Errorf("failed to generate Nginx site config: %w", err)
	}

	// Start or reload Nginx
	// On Windows, reload can be flaky. We'll force a restart to ensure config is applied.
	if m.nginxService.IsRunning() {
		m.nginxService.Stop()
	}

	if err := m.nginxService.Start(); err != nil {
		php.Stop()
		return fmt.Errorf("failed to start Nginx: %w", err)
	}

	// Create database if needed
	if cfg.Database.Name != "" {
		if err := m.dbManager.CreateDatabase(cfg.Database.Name); err != nil {
			fmt.Printf("Warning: failed to create database: %v\n", err)
		}

		// Create user if password not set, otherwise ensure user exists and has privileges
		if cfg.Database.Password == "" {
			password, err := m.dbManager.CreateUser(cfg.Database.Name, cfg.Database.User)
			if err == nil {
				cfg.Database.Password = password
			} else {
				return fmt.Errorf("failed to create database user: %w", err)
			}
		} else {
			if err := m.dbManager.EnsureUser(cfg.Database.Name, cfg.Database.User, cfg.Database.Password); err != nil {
				return fmt.Errorf("failed to ensure database user: %w", err)
			}
		}
	}

	// Auto-configure WordPress (generate wp-config.php) if needed
	if cfg.Project.Type == config.ProjectTypeWordPress {
		phpIniPath := filepath.Join(phpPath, "php.ini")
		if err := m.configureWordPress(projectName, cfg, phpPath, phpIniPath); err != nil {
			return fmt.Errorf("failed to configure WordPress: %w", err)
		}

		// Ensure Live Link support plugin is present
		if err := m.ensureLiveLinkPlugin(projectName, cfg.Project.Domain); err != nil {
			fmt.Printf("Warning: failed to install live link plugin: %v\n", err)
		}
	}

	// Helper: Deploy Adminer (Database Manager)
	if err := m.ensureAdminerInSite(projectName); err != nil {
		fmt.Printf("Warning: failed to deploy Adminer: %v\n", err)
	}

	m.configs[projectName] = cfg

	return nil
}

// configureWordPress installs and configures WordPress.
func (m *Manager) configureWordPress(projectName string, cfg *config.ProjectConfig, phpPath, phpIniPath string) error {
	wwwPath := filepath.Join(m.dataPath, "apps", projectName, "www")
	wpConfigPath := filepath.Join(wwwPath, "wp-config.php")

	wpCliPhar := filepath.Join(m.binaryPath, "tools", "wp-cli.phar")
	phpExe := filepath.Join(phpPath, "php.exe")
	// Add PHP directory to PATH for DLLs
	newPath := phpPath + string(os.PathListSeparator) + os.Getenv("PATH")
	env := append(os.Environ(), fmt.Sprintf("PATH=%s", newPath))
	dbHost := fmt.Sprintf("127.0.0.1:%d", m.dbManager.GetPort())

	// 1. Generate wp-config.php if missing, or update port if exists
	if _, err := os.Stat(wpConfigPath); err != nil {
		fmt.Printf("Generating wp-config.php for %s...\n", projectName)

		// Run 'core config'
		cmdConfig := exec.Command(phpExe, "-c", phpIniPath, wpCliPhar, "core", "config",
			fmt.Sprintf("--dbname=%s", cfg.Database.Name),
			fmt.Sprintf("--dbuser=%s", cfg.Database.User),
			fmt.Sprintf("--dbpass=%s", cfg.Database.Password),
			fmt.Sprintf("--dbhost=%s", dbHost),
			"--skip-check",
		)
		cmdConfig.Dir = wwwPath
		cmdConfig.Env = env
		cmdConfig.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

		if output, err := cmdConfig.CombinedOutput(); err != nil {
			return fmt.Errorf("wp-cli config failed: %s: %w", string(output), err)
		}
	} else {

		// Update port in existing config to handle dynamic port changes
		fmt.Printf("Syncing port in wp-config.php for %s to %s...\n", projectName, dbHost)
		cmdSync := exec.Command(phpExe, "-c", phpIniPath, wpCliPhar, "config", "set", "DB_HOST", dbHost)
		cmdSync.Dir = wwwPath
		cmdSync.Env = env
		cmdSync.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmdSync.Run(); err != nil {
			fmt.Printf("Warning: failed to sync port: %v\n", err)
		} else {
			fmt.Println("Port sync completed successfully.")
		}
	}

	// 2. Check if installed and run 'core install' if needed

	cmdCheck := exec.Command(phpExe, "-c", phpIniPath, wpCliPhar, "core", "is-installed")
	cmdCheck.Dir = wwwPath
	cmdCheck.Env = env
	cmdCheck.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	if err := cmdCheck.Run(); err != nil {
		// Not installed (exit code 1) or error. Try to install.

		// Defaults if not in config (backward compatibility / safety)
		adminUser := cfg.WordPress.AdminUser
		if adminUser == "" {
			adminUser = "admin"
		}

		adminPass := cfg.WordPress.AdminPassword
		if adminPass == "" {
			adminPass = "password"
		}

		adminEmail := cfg.WordPress.AdminEmail
		if adminEmail == "" {
			adminEmail = "admin@example.com"
		}

		siteTitle := cfg.WordPress.SiteTitle
		if siteTitle == "" {
			siteTitle = projectName
		}

		url := fmt.Sprintf("http://%s.test", projectName) // Assumption, or use cfg.Project.Domain
		if cfg.Project.Domain != "" {
			url = "http://" + cfg.Project.Domain
		}

		fmt.Printf("Installing WordPress for %s at %s...\n", projectName, url)

		cmdInstall := exec.Command(phpExe, "-c", phpIniPath, wpCliPhar, "core", "install",
			fmt.Sprintf("--url=%s", url),
			fmt.Sprintf("--title=%s", siteTitle),
			fmt.Sprintf("--admin_user=%s", adminUser),
			fmt.Sprintf("--admin_password=%s", adminPass),
			fmt.Sprintf("--admin_email=%s", adminEmail),
			"--skip-email",
		)
		cmdInstall.Dir = wwwPath
		cmdInstall.Env = env
		cmdInstall.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

		if output, err := cmdInstall.CombinedOutput(); err != nil {
			// CRITICAL: If install fails, delete wp-config.php so we don't have a broken state
			fmt.Printf("Error: wp core install failed: %s. Cleaning up wp-config.php...\n", string(output))
			os.Remove(wpConfigPath)
			return fmt.Errorf("wp-cli install failed: %s: %w", string(output), err)
		}

		fmt.Printf("WordPress installed successfully for %s.\n", projectName)
	}

	return nil
}

// StopProject stops all services for a project.
func (m *Manager) StopProject(projectName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Stop PHP service
	if php, exists := m.phpServices[projectName]; exists {
		if err := php.Stop(); err != nil {
			return fmt.Errorf("failed to stop PHP: %w", err)
		}
		delete(m.phpServices, projectName)
	}

	// Remove Nginx site config
	if m.nginxService != nil {
		m.nginxService.RemoveSiteConfig(projectName)
	}

	// Reload Nginx
	if m.nginxService != nil && m.nginxService.IsRunning() {
		m.nginxService.Reload()
	}

	// Release ports
	m.portManager.ReleaseProjectPorts(projectName)

	delete(m.configs, projectName)

	return nil
}

// GetProjectStatus returns the status of all services for a project.
func (m *Manager) GetProjectStatus(projectName string) *ProjectStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	status := &ProjectStatus{
		ProjectName: projectName,
		MariaDB:     StatusStopped,
		PHP:         StatusStopped,
		Nginx:       StatusStopped,
	}

	if m.dbManager.IsRunning() {
		status.MariaDB = StatusRunning
	}

	if php, exists := m.phpServices[projectName]; exists && php.IsRunning() {
		status.PHP = StatusRunning
		status.PHPPort = php.GetPort()
	}

	// Always return configured Nginx port if available, even if service is down
	if cfg, exists := m.configs[projectName]; exists {
		status.NginxPort = cfg.Nginx.Port
	}

	if m.nginxService != nil && m.nginxService.IsRunning() {
		status.Nginx = StatusRunning
	}

	return status
}

// GetAllProjectStatus returns the status of all projects.
func (m *Manager) GetAllProjectStatus() map[string]*ProjectStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	statuses := make(map[string]*ProjectStatus)
	for name := range m.phpServices {
		statuses[name] = m.GetProjectStatus(name)
	}
	return statuses
}

// Shutdown stops all services and cleans up.
func (m *Manager) Shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Stop all PHP services
	for _, php := range m.phpServices {
		php.Stop()
	}
	m.phpServices = make(map[string]*PHP)

	// Stop Nginx
	if m.nginxService != nil {
		m.nginxService.Stop()
	}

	// Stop MariaDB
	m.dbManager.Stop()

	// Stop MailHog
	if m.mailHogService != nil {
		m.mailHogService.Stop()
	}

	// Shutdown supervisor
	m.supervisor.Shutdown()
}

// GetDBManager returns the database manager.
func (m *Manager) GetDBManager() *database.Manager {
	return m.dbManager
}

// IsMariaDBRunning checks if MariaDB is running.
func (m *Manager) IsMariaDBRunning() bool {
	return m.dbManager.IsRunning()
}

// RestartAllPHP restarts all running PHP services.
func (m *Manager) RestartAllPHP() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, php := range m.phpServices {
		if php.IsRunning() {
			if err := php.Stop(); err != nil {
				return fmt.Errorf("failed to stop PHP for %s: %w", name, err)
			}
			if err := php.Start(); err != nil {
				return fmt.Errorf("failed to start PHP for %s: %w", name, err)
			}
		}
	}
	return nil
}

// StartLiveLink starts a live link for the project.
func (m *Manager) StartLiveLink(projectName string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// check if project exists
	cfg, ok := m.configs[projectName]
	if !ok {
		return "", fmt.Errorf("project not found or not loaded")
	}

	// Check if running
	if m.nginxService == nil || !m.nginxService.IsRunning() {
		return "", fmt.Errorf("nginx is not running")
	}

	// Get port
	port := cfg.Nginx.Port
	if port == 0 {
		return "", fmt.Errorf("project is not running (no port assigned)")
	}

	// Unlock during start
	m.mu.Unlock()
	url, err := m.cloudflaredService.Start(port)
	m.mu.Lock()

	return url, err
}

// StopLiveLink stops the live link.
func (m *Manager) StopLiveLink() {
	m.cloudflaredService.Stop()
}

// GetLiveLinkStatus returns the current live link URL if running.
func (m *Manager) GetLiveLinkStatus() string {
	return m.cloudflaredService.GetPublicURL()
}

// ensureLiveLinkPlugin creates a mu-plugin to handle dynamic URLs for Cloudflare Tunnel
func (m *Manager) ensureLiveLinkPlugin(projectName, localDomain string) error {
	muPluginsDir := filepath.Join(m.dataPath, "apps", projectName, "www", "wp-content", "mu-plugins")
	if err := os.MkdirAll(muPluginsDir, 0755); err != nil {
		return err
	}

	// We inject the specific local domain to be replaced
	content := fmt.Sprintf(`<?php
/**
 * Plugin Name: NovaWP Live Link Support
 * Description: Enables WordPress to work correctly behind Cloudflare Tunnels (Live Link).
 * Version: 1.1
 * Author: NovaWP
 */

// Exit if not Cloudflare
if (!isset($_SERVER['HTTP_HOST']) || strpos($_SERVER['HTTP_HOST'], '.trycloudflare.com') === false) {
    return;
}

// 1. Fix SSL detection behind proxy
if (isset($_SERVER['HTTP_X_FORWARDED_PROTO']) && $_SERVER['HTTP_X_FORWARDED_PROTO'] === 'https') {
    $_SERVER['HTTPS'] = 'on';
}

// 2. Dynamic Site URL & Home
add_filter('option_siteurl', 'novawp_live_link_host');
add_filter('option_home', 'novawp_live_link_host');

function novawp_live_link_host($url) {
    return novawp_get_live_url();
}

function novawp_get_live_url() {
    $proto = (isset($_SERVER['HTTPS']) && $_SERVER['HTTPS'] === 'on') ? 'https://' : 'http://';
    return $proto . $_SERVER['HTTP_HOST'];
}

// 3. Global Content Replacement (Fixes images, assets, scripts loaded via absolute local URLs)
if (!defined('NOVAWP_LOCAL_DOMAIN')) {
    define('NOVAWP_LOCAL_DOMAIN', '%s');
}

function novawp_buffer_start() {
    ob_start('novawp_replace_urls');
}

function novawp_buffer_end() {
    if (ob_get_length()) {
        @ob_end_flush();
    }
}

// Hook into init to start buffering early
add_action('init', 'novawp_buffer_start');
add_action('shutdown', 'novawp_buffer_end');

function novawp_replace_urls($buffer) {
    $local_domain = NOVAWP_LOCAL_DOMAIN;
    $live_url = novawp_get_live_url();
    
    // Simple HTTP replacement
    $buffer = str_replace('http://' . $local_domain, $live_url, $buffer);
    $buffer = str_replace('https://' . $local_domain, $live_url, $buffer); // In case it was https
    
    // JSON encoded strings (often used in JS configs)
    $local_json = str_replace('/', '\/', 'http://' . $local_domain);
    $live_json = str_replace('/', '\/', $live_url);
    $buffer = str_replace($local_json, $live_json, $buffer);

    return $buffer;
}
`, localDomain)

	return os.WriteFile(filepath.Join(muPluginsDir, "novawp-livelink.php"), []byte(content), 0644)
}

// ensureAdminerInSite copies adminer.php to the site's web root.
func (m *Manager) ensureAdminerInSite(projectName string) error {
	dm := m.getDownloader()
	if !dm.IsAdminerInstalled() {
		if err := dm.EnsureAdminer(); err != nil {
			return fmt.Errorf("failed to download Adminer: %w", err)
		}
	}

	src := filepath.Join(m.binaryPath, "tools", "adminer.php")
	dst := filepath.Join(m.dataPath, "apps", projectName, "www", "adminer.php")

	// Check if already exists
	// updated: always overwrite to ensure we have the latest version (fixes 4.8.1 PHP 8.2 issues)
	// if _, err := os.Stat(dst); err == nil {
	// 	return nil
	// }

	// Copy file
	input, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	return os.WriteFile(dst, input, 0644)
}

func (m *Manager) getDownloader() *downloader.Manager {
	return downloader.NewManager(m.binaryPath)
}
