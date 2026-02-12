// Package service provides Nginx service management.
package service

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"text/template"

	"novawp/internal/platform"
)

// Nginx represents an Nginx service instance.
type Nginx struct {
	binaryPath string
	configDir  string
	cmd        *exec.Cmd
}

// NewNginx creates a new Nginx service.
func NewNginx(binaryPath, configDir string) *Nginx {
	return &Nginx{
		binaryPath: binaryPath,
		configDir:  configDir,
	}
}

// nginxMainConfigTemplate is the template for nginx.conf
const nginxMainConfigTemplate = `worker_processes  1;

error_log  {{.LogPath}}/nginx-error.log;
pid        {{.ConfigDir}}/nginx.pid;

events {
    worker_connections  1024;
}

http {
    include       mime.types;
    default_type  application/octet-stream;

    sendfile        on;
    keepalive_timeout  65;

    access_log  {{.LogPath}}/nginx-access.log;

    include {{.SitesDir}}/*.conf;
}
`

// NginxMainConfigData holds data for the main nginx.conf template.
type NginxMainConfigData struct {
	ConfigDir string
	LogPath   string
	SitesDir  string
}

// nginxSiteConfigTemplate is the template for per-site configuration
const nginxSiteConfigTemplate = `server {
    listen {{.Port}};
    listen 443 ssl;
    server_name {{.Domain}} localhost;
    root {{.DocumentRoot}};
    index index.php index.html index.htm;

    ssl_certificate {{.CertPath}};
    ssl_certificate_key {{.KeyPath}};

    access_log {{.LogPath}}/{{.ProjectName}}-access.log;
    error_log {{.LogPath}}/{{.ProjectName}}-error.log;

    location / {
        try_files $uri $uri/ /index.php?$args;
    }

    location ~ \.php$ {
        fastcgi_pass 127.0.0.1:{{.PHPPort}};
        fastcgi_index index.php;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        include fastcgi_params;
    }

    location ~ /\.ht {
        deny all;
    }
}
`

// NginxSiteConfigData holds data for per-site configuration.
type NginxSiteConfigData struct {
	Port         int
	Domain       string
	DocumentRoot string
	PHPPort      int
	ProjectName  string
	LogPath      string
	CertPath     string
	KeyPath      string
}

// GenerateMainConfig generates the main nginx.conf file.
func (n *Nginx) GenerateMainConfig(logPath string) error {
	sitesDir := filepath.Join(n.configDir, "sites-enabled")

	// Ensure directories exist
	for _, dir := range []string{n.configDir, sitesDir, logPath} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	tmpl, err := template.New("nginx-main").Parse(nginxMainConfigTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse main config template: %w", err)
	}

	configPath := filepath.Join(n.configDir, "nginx.conf")
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create main config file: %w", err)
	}
	defer file.Close()

	data := NginxMainConfigData{
		ConfigDir: filepath.ToSlash(n.configDir),
		LogPath:   filepath.ToSlash(logPath),
		SitesDir:  filepath.ToSlash(sitesDir),
	}

	// Copy standard config files (mime.types, fastcgi_params)
	standardFiles := []string{"mime.types", "fastcgi_params"}
	for _, name := range standardFiles {
		src := filepath.Join(n.binaryPath, "conf", name)
		dst := filepath.Join(n.configDir, name)
		if err := copyFile(src, dst); err != nil {
			fmt.Printf("Warning: failed to copy %s: %v\n", name, err)
		}
	}

	return tmpl.Execute(file, data)
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// GenerateSiteConfig generates a site configuration file.
func (n *Nginx) GenerateSiteConfig(projectName, domain, documentRoot, logPath string, port, phpPort int, certPath, keyPath string) error {
	sitesDir := filepath.Join(n.configDir, "sites-enabled")

	if err := os.MkdirAll(sitesDir, 0755); err != nil {
		return fmt.Errorf("failed to create sites directory: %w", err)
	}

	tmpl, err := template.New("nginx-site").Parse(nginxSiteConfigTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse site config template: %w", err)
	}

	configPath := filepath.Join(sitesDir, fmt.Sprintf("%s.conf", projectName))
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create site config file: %w", err)
	}
	defer file.Close()

	data := NginxSiteConfigData{
		Port:         port,
		Domain:       domain,
		DocumentRoot: filepath.ToSlash(documentRoot),
		PHPPort:      phpPort,
		ProjectName:  projectName,
		LogPath:      filepath.ToSlash(logPath),
		CertPath:     filepath.ToSlash(certPath),
		KeyPath:      filepath.ToSlash(keyPath),
	}

	return tmpl.Execute(file, data)
}

// RemoveSiteConfig removes a site configuration file.
func (n *Nginx) RemoveSiteConfig(projectName string) error {
	sitesDir := filepath.Join(n.configDir, "sites-enabled")
	configPath := filepath.Join(sitesDir, fmt.Sprintf("%s.conf", projectName))
	return os.Remove(configPath)
}

// Start starts the Nginx process.
func (n *Nginx) Start() error {
	if n.cmd != nil && n.cmd.Process != nil {
		return nil // Already running
	}

	// Kill ALL existing nginx processes to prevent duplicates
	killAllCmd := exec.Command("taskkill", "/IM", "nginx.exe", "/F")
	killAllCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = killAllCmd.Run() // Best effort, ignore errors if no nginx running

	nginxExe := filepath.Join(n.binaryPath, "nginx.exe")
	configPath := filepath.Join(n.configDir, "nginx.conf")

	// Clean stale PID file
	pidPath := filepath.Join(n.configDir, "nginx.pid")
	os.Remove(pidPath)

	// Critical: Ensure logs and temp directories exist relative to binary
	// Windows Nginx requires these even if custom paths are set in config
	for _, dir := range []string{"logs", "temp"} {
		dirPath := filepath.Join(n.binaryPath, dir)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("failed to create Nginx %s directory: %w", dir, err)
		}
	}

	n.cmd = exec.Command(nginxExe, "-c", configPath)
	n.cmd.Dir = n.configDir // Set CWD to config dir so relative includes work

	if platform.Manager.HideProcessWindow() {
		n.cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
		}
	}

	if err := n.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start Nginx: %w", err)
	}

	return nil
}

// Stop stops the Nginx process.
func (n *Nginx) Stop() error {
	// First try graceful stop via nginx -s stop
	if n.cmd != nil && n.cmd.Process != nil {
		nginxExe := filepath.Join(n.binaryPath, "nginx.exe")
		configPath := filepath.Join(n.configDir, "nginx.conf")

		stopCmd := exec.Command(nginxExe, "-c", configPath, "-s", "stop")
		stopCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = stopCmd.Run()
	}

	// Force kill ALL nginx.exe processes to prevent orphans
	killAllCmd := exec.Command("taskkill", "/IM", "nginx.exe", "/F")
	killAllCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = killAllCmd.Run()

	// Clean stale PID file
	pidPath := filepath.Join(n.configDir, "nginx.pid")
	os.Remove(pidPath)

	n.cmd = nil
	return nil
}

// Reload reloads the Nginx configuration.
func (n *Nginx) Reload() error {
	if n.IsRunning() {
		// Nginx is running, try to reload
		nginxExe := filepath.Join(n.binaryPath, "nginx.exe")
		configPath := filepath.Join(n.configDir, "nginx.conf")

		reloadCmd := exec.Command(nginxExe, "-c", configPath, "-s", "reload")
		reloadCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

		output, err := reloadCmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to reload Nginx: %s: %w", string(output), err)
		}
		return nil
	}

	// Not running, just Start
	return n.Start()
}

// IsRunning checks if Nginx is running.
func (n *Nginx) IsRunning() bool {
	// 1. Check internal process state
	if n.cmd != nil && n.cmd.Process != nil {
		if n.cmd.ProcessState != nil && n.cmd.ProcessState.Exited() {
			return false
		}
		return true
	}

	// 2. Fallback: Check if PID file exists
	pidPath := filepath.Join(n.configDir, "nginx.pid")
	if _, err := os.Stat(pidPath); err == nil {
		return true
	}

	return false
}
