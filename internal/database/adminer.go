// Package database provides Adminer web interface serving.
package database

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// AdminerManager handles Adminer deployment for projects.
type AdminerManager struct {
	dataPath string
}

// AdminerURL is the download URL for Adminer.
const AdminerURL = "https://www.adminer.org/latest.php"

// NewAdminerManager creates a new Adminer manager.
func NewAdminerManager(dataPath string) *AdminerManager {
	return &AdminerManager{
		dataPath: dataPath,
	}
}

// EnsureAdminer downloads Adminer if not present.
func (am *AdminerManager) EnsureAdminer() error {
	adminerPath := filepath.Join(am.dataPath, "tools", "adminer.php")

	if _, err := os.Stat(adminerPath); err == nil {
		return nil // Already exists
	}

	// Create directory
	if err := os.MkdirAll(filepath.Dir(adminerPath), 0755); err != nil {
		return err
	}

	// Download Adminer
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
	return err
}

// DeployToProject deploys Adminer to a project's www directory.
func (am *AdminerManager) DeployToProject(projectName string) error {
	srcPath := filepath.Join(am.dataPath, "tools", "adminer.php")
	dstPath := filepath.Join(am.dataPath, "apps", projectName, "www", "adminer.php")

	// Ensure Adminer is downloaded
	if err := am.EnsureAdminer(); err != nil {
		return err
	}

	// Copy to project
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// GetAdminerURL returns the URL to access Adminer for a project.
func (am *AdminerManager) GetAdminerURL(projectDomain string, projectPort int) string {
	return fmt.Sprintf("http://%s:%d/adminer.php", projectDomain, projectPort)
}
