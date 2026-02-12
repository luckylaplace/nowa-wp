package templates

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"syscall"
)

// Service handles template operations.
type Service struct {
	binaryPath string
}

// NewService creates a new template service.
func NewService(binaryPath string) *Service {
	return &Service{
		binaryPath: binaryPath,
	}
}

// ApplyTemplate applies the given template to a WordPress installation.
func (s *Service) ApplyTemplate(projectPath string, template Template) error {
	wpPath := filepath.Join(projectPath, "www")

	// Helper to run WP-CLI commands
	runWP := func(args ...string) error {
		phpPath := filepath.Join(s.binaryPath, "php", "8.2", "php.exe") // Using 8.2 as default cli executor
		wpCliPath := filepath.Join(s.binaryPath, "wp-cli.phar")

		cmdArgs := append([]string{wpCliPath, "--path=" + wpPath}, args...)
		cmd := exec.Command(phpPath, cmdArgs...)

		// Hide window
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("wp-cli error: %s: %w", string(output), err)
		}
		return nil
	}

	// 1. Install Theme if specified
	if template.Theme != "" && template.Theme != "twentytwentyfour" { // Skip default
		if err := runWP("theme", "install", template.Theme, "--activate"); err != nil {
			return fmt.Errorf("failed to install theme %s: %w", template.Theme, err)
		}
	}

	// 2. Install Plugins
	for _, plugin := range template.Plugins {
		if err := runWP("plugin", "install", plugin, "--activate"); err != nil {
			// Don't fail entire process for one plugin, but log it?
			// For now, return error to be safe.
			return fmt.Errorf("failed to install plugin %s: %w", plugin, err)
		}
	}

	return nil
}
