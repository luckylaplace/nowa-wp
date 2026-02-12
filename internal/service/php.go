// Package service provides service management for NovaWP.
package service

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"text/template"
	"time"

	"novawp/internal/platform"
)

// PHP represents a PHP-FPM service instance.
type PHP struct {
	binaryPath string
	configPath string
	port       int
	version    string
	cmd        *exec.Cmd
}

// NewPHP creates a new PHP service.
func NewPHP(binaryPath, configPath string, port int, version string) *PHP {
	return &PHP{
		binaryPath: binaryPath,
		configPath: configPath,
		port:       port,
		version:    version,
	}
}

// phpFPMConfigTemplate is the template for php-fpm.conf
const phpFPMConfigTemplate = `[global]
error_log = {{.LogPath}}/php-fpm-error.log

[www]
listen = 127.0.0.1:{{.Port}}
listen.allowed_clients = 127.0.0.1

pm = dynamic
pm.max_children = 5
pm.start_servers = 2
pm.min_spare_servers = 1
pm.max_spare_servers = 3

php_admin_value[error_log] = {{.LogPath}}/php-error.log
php_admin_flag[log_errors] = on
`

// PHPConfigData holds data for the PHP-FPM config template.
type PHPConfigData struct {
	Port    int
	LogPath string
}

// GenerateConfig generates the PHP-FPM configuration file.
func (p *PHP) GenerateConfig(logPath string) error {
	// Ensure config directory exists
	if err := os.MkdirAll(filepath.Dir(p.configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Ensure log directory exists
	if err := os.MkdirAll(logPath, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	tmpl, err := template.New("php-fpm").Parse(phpFPMConfigTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse config template: %w", err)
	}

	file, err := os.Create(p.configPath)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer file.Close()

	data := PHPConfigData{
		Port:    p.port,
		LogPath: filepath.ToSlash(logPath), // Use forward slashes for PHP
	}

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// Start starts the PHP-FPM process.
func (p *PHP) Start() error {
	if p.cmd != nil && p.cmd.Process != nil {
		return nil // Already running
	}

	// Ensure php.ini exists and is configured
	if err := p.ensurePHPIni(); err != nil {
		fmt.Printf("Warning: failed to configure php.ini: %v\n", err)
	}

	// On Windows, use php-cgi.exe with -b flag for FastCGI
	phpCGI := filepath.Join(p.binaryPath, "php-cgi.exe")

	// Locate php.ini
	phpIni := filepath.Join(p.binaryPath, "php.ini")

	args := []string{
		"-b", fmt.Sprintf("127.0.0.1:%d", p.port),
	}

	if _, err := os.Stat(phpIni); err == nil {
		args = append(args, "-c", phpIni)
	}

	// Force absolute extension_dir and critical extensions via command line to override any ini issues
	// updated: rely on php.ini for extensions to avoid "Module already loaded" warnings
	// extDir is already ensured in php.ini by ensurePHPIni()
	/*
		extDir := filepath.ToSlash(filepath.Join(p.binaryPath, "ext"))
		args = append(args,
			"-d", fmt.Sprintf("extension_dir=\"%s\"", extDir),
			"-d", "extension=mysqli",
			"-d", "extension=curl",
			"-d", "extension=mbstring",
			"-d", "extension=openssl",
			"-d", "extension=gd",
		)
	*/

	p.cmd = exec.Command(phpCGI, args...)
	p.cmd.Dir = p.binaryPath

	// Add PHP directory to PATH to ensure DLLs (like libcrypto-*.dll) dependencies are found
	newPath := p.binaryPath + string(os.PathListSeparator) + os.Getenv("PATH")

	p.cmd.Env = append(os.Environ(),
		fmt.Sprintf("PATH=%s", newPath),
		"PHP_FCGI_CHILDREN=5",
		"PHP_FCGI_MAX_REQUESTS=1000",
	)

	if platform.Manager.HideProcessWindow() {
		p.cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
		}
	}

	if err := p.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start PHP-CGI: %w", err)
	}

	// Wait for PHP-CGI to be ready to accept connections
	return p.waitForReady()
}

// Stop stops the PHP-FPM process.
func (p *PHP) Stop() error {
	if p.cmd == nil || p.cmd.Process == nil {
		return nil
	}

	killCmd := exec.Command("taskkill", "/PID", fmt.Sprintf("%d", p.cmd.Process.Pid), "/T", "/F")
	killCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = killCmd.Run()

	p.cmd = nil
	return nil
}

// IsRunning checks if PHP-FPM is running.
func (p *PHP) IsRunning() bool {
	return p.cmd != nil && p.cmd.Process != nil
}

// GetPort returns the PHP-FPM port.
func (p *PHP) GetPort() int {
	return p.port
}

// GetVersion returns the PHP version.
func (p *PHP) GetVersion() string {
	return p.version
}

// ensurePHPIni checks if php.ini exists, and if not, creates it from the development template
// with required extensions enabled.
func (p *PHP) ensurePHPIni() error {
	phpIni := filepath.Join(p.binaryPath, "php.ini")

	// Always start fresh from template to prevent corruption from repeated appends
	src := filepath.Join(p.binaryPath, "php.ini-development")
	if _, err := os.Stat(src); err != nil {
		src = filepath.Join(p.binaryPath, "php.ini-production")
		if _, err := os.Stat(src); err != nil {
			return fmt.Errorf("neither php.ini-development nor php.ini-production found in %s", p.binaryPath)
		}
	}

	content, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("failed to read php.ini template: %w", err)
	}

	config := string(content)
	extDir := filepath.ToSlash(filepath.Join(p.binaryPath, "ext"))

	// Extensions to enable (ensure they are enabled)
	replacements := map[string]string{
		";extension=curl":     "extension=curl",
		";extension=mbstring": "extension=mbstring",
		";extension=mysqli":   "extension=mysqli",
		";extension=openssl":  "extension=openssl",
		";extension=gd":       "extension=gd",
	}

	for old, new := range replacements {
		// Replace only if commented out
		config = strings.Replace(config, old, new, 1)
	}

	// Always append our required config cleanly at the end
	var sb strings.Builder
	sb.WriteString(config)
	sb.WriteString("\n\n;;;;;;;;;;;;;;;;;;;;\n")
	sb.WriteString("; NovaWP Configuration ;\n")
	sb.WriteString(";;;;;;;;;;;;;;;;;;;;\n")

	// Extension Dir
	sb.WriteString(fmt.Sprintf("extension_dir = \"%s\"\n", extDir))

	// CGI Configuration (Fixes 403 Forbidden on Windows Nginx)
	sb.WriteString("cgi.force_redirect = 0\n")
	sb.WriteString("cgi.fix_pathinfo = 1\n")

	// MailHog Configuration
	sb.WriteString("[mail function]\n")
	sb.WriteString("SMTP = localhost\n")
	sb.WriteString("smtp_port = 1025\n")
	sb.WriteString("sendmail_from = nova@local.test\n")

	if err := os.WriteFile(phpIni, []byte(sb.String()), 0644); err != nil {
		return fmt.Errorf("failed to write php.ini: %w", err)
	}

	return nil
}

// waitForReady waits for PHP-CGI to be ready to accept FastCGI connections.
func (p *PHP) waitForReady() error {
	addr := fmt.Sprintf("127.0.0.1:%d", p.port)
	for i := 0; i < 30; i++ {
		conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("PHP-CGI failed to start within timeout")
}
