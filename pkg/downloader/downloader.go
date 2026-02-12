// Package downloader handles binary downloads for NovaWP.
package downloader

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// PHPVersions defines available PHP versions with download URLs
var PHPVersions = map[string]string{
	"8.4": "https://windows.php.net/downloads/releases/php-8.4.16-nts-Win32-vs17-x64.zip",
	"8.3": "https://windows.php.net/downloads/releases/php-8.3.29-nts-Win32-vs16-x64.zip",
	"8.2": "https://windows.php.net/downloads/releases/php-8.2.30-nts-Win32-vs16-x64.zip",
	"8.1": "https://windows.php.net/downloads/releases/php-8.1.34-nts-Win32-vs16-x64.zip",
	"8.0": "https://windows.php.net/downloads/releases/php-8.0.30-nts-Win32-vs16-x64.zip",
	"7.4": "https://windows.php.net/downloads/releases/php-7.4.33-nts-Win32-vc15-x64.zip",
}

// NginxURL is the download URL for Nginx
const NginxURL = "https://nginx.org/download/nginx-1.26.2.zip"

// MariaDBURL is the download URL for MariaDB
const MariaDBURL = "https://archive.mariadb.org/mariadb-11.5.2/winx64-packages/mariadb-11.5.2-winx64.zip"

// WPCliURL is the download URL for WP-CLI
const WPCliURL = "https://raw.githubusercontent.com/wp-cli/builds/gh-pages/phar/wp-cli.phar"

// CloudflaredURL is the download URL for Cloudflared
const CloudflaredURL = "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe"

// MailHogURL is the download URL for MailHog
const MailHogURL = "https://github.com/mailhog/MailHog/releases/download/v1.0.1/MailHog_windows_amd64.exe"

// AdminerURL is the download URL for Adminer
const AdminerURL = "https://github.com/vrana/adminer/releases/download/v4.8.4/adminer-4.8.4.php"

// Manager handles binary downloads.
type Manager struct {
	binaryPath string
	onProgress func(message string, percent int)
}

// NewManager creates a new Manager
func NewManager(binaryPath string) *Manager {
	return &Manager{
		binaryPath: binaryPath,
		onProgress: func(message string, percent int) {},
	}
}

func (m *Manager) SetProgressCallback(fn func(string, int)) {
	m.onProgress = fn
}

func (m *Manager) progress(message string, percent int) {
	if m.onProgress != nil {
		m.onProgress(message, percent)
	}
}

// EnsurePHP ensures PHP is downloaded for the given version.
func (m *Manager) EnsurePHP(version string) error {
	phpPath := filepath.Join(m.binaryPath, "php", version)
	phpExe := filepath.Join(phpPath, "php.exe")

	if _, err := os.Stat(phpExe); err == nil {
		return nil // Already exists
	}

	url, exists := PHPVersions[version]
	if !exists {
		return fmt.Errorf("unsupported PHP version: %s", version)
	}

	m.progress(fmt.Sprintf("Downloading PHP %s...", version), 0)

	// Download to temp file
	tempFile, err := m.downloadFile(url)
	if err != nil {
		return fmt.Errorf("failed to download PHP: %w", err)
	}
	defer os.Remove(tempFile)

	m.progress(fmt.Sprintf("Extracting PHP %s...", version), 50)

	// Extract
	if err := m.extractZip(tempFile, phpPath); err != nil {
		return fmt.Errorf("failed to extract PHP: %w", err)
	}

	m.progress(fmt.Sprintf("PHP %s ready", version), 100)
	return nil
}

// EnsureNginx ensures Nginx is downloaded.
func (m *Manager) EnsureNginx() error {
	nginxPath := filepath.Join(m.binaryPath, "nginx")
	nginxExe := filepath.Join(nginxPath, "nginx.exe")

	nginxConf := filepath.Join(nginxPath, "conf", "mime.types")

	if _, err := os.Stat(nginxExe); err == nil {
		if _, err := os.Stat(nginxConf); err == nil {
			return nil // Already exists and valid
		}
		// If corrupted, remove directory to ensure clean install
		os.RemoveAll(nginxPath)
	}

	m.progress("Downloading Nginx...", 0)

	tempFile, err := m.downloadFile(NginxURL)
	if err != nil {
		return fmt.Errorf("failed to download Nginx: %w", err)
	}
	defer os.Remove(tempFile)

	m.progress("Extracting Nginx...", 50)

	// Extract to temp dir first
	tempDir, err := os.MkdirTemp("", "nginx-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)

	if err := m.extractZip(tempFile, tempDir); err != nil {
		return fmt.Errorf("failed to extract Nginx: %w", err)
	}

	// Find and move nginx directory
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		return fmt.Errorf("failed to read temp dir: %w", err)
	}

	found := false
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "nginx-") {
			srcPath := filepath.Join(tempDir, entry.Name())

			// Remove destination if exists (just in case)
			os.RemoveAll(nginxPath)

			if err := os.Rename(srcPath, nginxPath); err != nil {
				// Try copy if rename fails (cross-drive move)
				if copyErr := m.copyDir(srcPath, nginxPath); copyErr != nil {
					return fmt.Errorf("failed to move/copy Nginx: %v (copy error: %v)", err, copyErr)
				}
			}
			found = true
			break
		}
	}

	if !found {
		// Debug: list what WAS found
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		return fmt.Errorf("nginx directory not found in zip. Contents: %v", names)
	}

	// Verify installation
	if _, err := os.Stat(nginxExe); err != nil {
		return fmt.Errorf("nginx.exe not found after installation at %s", nginxExe)
	}

	m.progress("Nginx ready", 100)
	return nil
}

// EnsureMariaDB ensures MariaDB is downloaded.
func (m *Manager) EnsureMariaDB() error {
	mariadbPath := filepath.Join(m.binaryPath, "mariadb")
	mysqldExe := filepath.Join(mariadbPath, "bin", "mysqld.exe")

	// Check for new binary name first (mariadbd.exe)
	if _, err := os.Stat(filepath.Join(m.binaryPath, "mariadb", "bin", "mariadbd.exe")); err == nil {
		return nil
	}
	// Fallback to old binary name
	if _, err := os.Stat(mysqldExe); err == nil {
		return nil
	}

	m.progress("Downloading MariaDB...", 0)

	tempFile, err := m.downloadFile(MariaDBURL)
	if err != nil {
		return fmt.Errorf("failed to download MariaDB: %w", err)
	}
	defer os.Remove(tempFile)

	m.progress("Extracting MariaDB...", 50)

	tempDir, err := os.MkdirTemp("", "mariadb-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)

	if err := m.extractZip(tempFile, tempDir); err != nil {
		return fmt.Errorf("failed to extract MariaDB: %w", err)
	}

	// Find and move mariadb directory
	entries, _ := os.ReadDir(tempDir)
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "mariadb-") {
			srcPath := filepath.Join(tempDir, entry.Name())
			if err := os.Rename(srcPath, mariadbPath); err != nil {
				return m.copyDir(srcPath, mariadbPath)
			}
			break
		}
	}

	m.progress("MariaDB ready", 100)
	return nil
}

// EnsureWPCli ensures WP-CLI is downloaded.
func (m *Manager) EnsureWPCli() error {
	toolsPath := filepath.Join(m.binaryPath, "tools")
	wpcliPath := filepath.Join(toolsPath, "wp-cli.phar")

	if _, err := os.Stat(wpcliPath); err == nil {
		return nil // Already exists
	}

	m.progress("Downloading WP-CLI...", 0)

	if err := os.MkdirAll(toolsPath, 0755); err != nil {
		return err
	}

	resp, err := http.Get(WPCliURL)
	if err != nil {
		return fmt.Errorf("failed to download WP-CLI: %w", err)
	}
	defer resp.Body.Close()

	file, err := os.Create(wpcliPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	m.progress("WP-CLI ready", 100)
	return err
}

// EnsureCloudflared ensures Cloudflared is downloaded.
func (m *Manager) EnsureCloudflared() error {
	cloudflaredExe := filepath.Join(m.binaryPath, "cloudflared.exe")
	if _, err := os.Stat(cloudflaredExe); err == nil {
		return nil // Already exists
	}

	m.progress("Downloading Cloudflared...", 0)

	// Cloudflared for Windows is a direct EXE download, not a zip
	resp, err := http.Get(CloudflaredURL)
	if err != nil {
		return fmt.Errorf("failed to download Cloudflared: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	outFile, err := os.Create(cloudflaredExe)
	if err != nil {
		return fmt.Errorf("failed to create cloudflared.exe: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to save cloudflared.exe: %w", err)
	}

	m.progress("Cloudflared ready", 100)
	return nil
}

// EnsureMailHog ensures MailHog is downloaded.
func (m *Manager) EnsureMailHog() error {
	mailhogExe := filepath.Join(m.binaryPath, "mailhog.exe")
	if _, err := os.Stat(mailhogExe); err == nil {
		return nil // Already exists
	}

	m.progress("Downloading MailHog...", 0)

	resp, err := http.Get(MailHogURL)
	if err != nil {
		return fmt.Errorf("failed to download MailHog: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	outFile, err := os.Create(mailhogExe)
	if err != nil {
		return fmt.Errorf("failed to create mailhog.exe: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to save mailhog.exe: %w", err)
	}

	m.progress("MailHog ready", 100)
	return nil
}

// EnsureAdminer ensures Adminer is downloaded.
func (m *Manager) EnsureAdminer() error {
	toolsPath := filepath.Join(m.binaryPath, "tools")
	adminerPath := filepath.Join(toolsPath, "adminer.php")

	if _, err := os.Stat(adminerPath); err == nil {
		return nil // Already exists
	}

	m.progress("Downloading Adminer...", 0)

	if err := os.MkdirAll(toolsPath, 0755); err != nil {
		return err
	}

	resp, err := http.Get(AdminerURL)
	if err != nil {
		return fmt.Errorf("failed to download Adminer: %w", err)
	}
	defer resp.Body.Close()

	file, err := os.Create(adminerPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	m.progress("Adminer ready", 100)
	return err
}

// EnsureAll downloads all required binaries.
func (m *Manager) EnsureAll(phpVersion string) error {
	if err := m.EnsurePHP(phpVersion); err != nil {
		return err
	}
	if err := m.EnsureNginx(); err != nil {
		return err
	}
	if err := m.EnsureMariaDB(); err != nil {
		return err
	}
	if err := m.EnsureWPCli(); err != nil {
		return err
	}
	if err := m.EnsureCloudflared(); err != nil {
		return err
	}
	if err := m.EnsureMailHog(); err != nil {
		return err
	}
	if err := m.EnsureAdminer(); err != nil {
		return err
	}
	return nil
}

// downloadFile downloads a file and returns the temp file path.
func (m *Manager) downloadFile(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	tempFile, err := os.CreateTemp("", "download-*.zip")
	if err != nil {
		return "", err
	}

	_, err = io.Copy(tempFile, resp.Body)
	tempFile.Close()

	if err != nil {
		os.Remove(tempFile.Name())
		return "", err
	}

	return tempFile.Name(), nil
}

// extractZip extracts a zip file to the destination path.
func (m *Manager) extractZip(zipPath, destPath string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	if err := os.MkdirAll(destPath, 0755); err != nil {
		return err
	}

	for _, f := range r.File {
		fpath := filepath.Join(destPath, f.Name)

		// Security check
		if !strings.HasPrefix(fpath, filepath.Clean(destPath)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path: %s", fpath)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, f.Mode())
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		_, err = io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()

		if err != nil {
			return err
		}
	}

	return nil
}

// copyDir copies a directory recursively.
func (m *Manager) copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(src, path)
		targetPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}

		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		dstFile, err := os.Create(targetPath)
		if err != nil {
			return err
		}
		defer dstFile.Close()

		_, err = io.Copy(dstFile, srcFile)
		return err
	})
}

// GetAvailablePHPVersions returns available PHP versions.
func GetAvailablePHPVersions() []string {
	versions := make([]string, 0, len(PHPVersions))
	for v := range PHPVersions {
		versions = append(versions, v)
	}
	return versions
}

// IsPHPInstalled checks if a PHP version is installed.
func (m *Manager) IsPHPInstalled(version string) bool {
	phpPath := filepath.Join(m.binaryPath, "php", version, "php.exe")
	_, err := os.Stat(phpPath)
	return err == nil
}

// IsNginxInstalled checks if Nginx is installed.
func (m *Manager) IsNginxInstalled() bool {
	nginxPath := filepath.Join(m.binaryPath, "nginx", "nginx.exe")
	if _, err := os.Stat(nginxPath); err != nil {
		return false
	}
	// Also check for conf/mime.types
	confPath := filepath.Join(m.binaryPath, "nginx", "conf", "mime.types")
	_, err := os.Stat(confPath)
	return err == nil
}

// IsMariaDBInstalled checks if MariaDB is installed.
func (m *Manager) IsMariaDBInstalled() bool {
	// Check for new binary name first (mariadbd.exe)
	if _, err := os.Stat(filepath.Join(m.binaryPath, "mariadb", "bin", "mariadbd.exe")); err == nil {
		return true
	}
	// Fallback to old binary name
	mariadbPath := filepath.Join(m.binaryPath, "mariadb", "bin", "mysqld.exe")
	_, err := os.Stat(mariadbPath)
	return err == nil
}

// IsCloudflaredInstalled checks if Cloudflared is installed.
func (m *Manager) IsCloudflaredInstalled() bool {
	cfPath := filepath.Join(m.binaryPath, "cloudflared.exe")
	_, err := os.Stat(cfPath)
	return err == nil
}

// IsMailHogInstalled checks if MailHog is installed.
func (m *Manager) IsMailHogInstalled() bool {
	mhPath := filepath.Join(m.binaryPath, "mailhog.exe")
	_, err := os.Stat(mhPath)
	return err == nil
}

// IsAdminerInstalled checks if Adminer is installed.
func (m *Manager) IsAdminerInstalled() bool {
	path := filepath.Join(m.binaryPath, "tools", "adminer.php")
	_, err := os.Stat(path)
	return err == nil
}
