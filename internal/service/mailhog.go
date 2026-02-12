package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"novawp/internal/platform"
)

// MailHog manages the MailHog process.
type MailHog struct {
	binaryPath string
	cmd        *exec.Cmd
	mu         sync.Mutex
}

// NewMailHog creates a new MailHog service.
func NewMailHog(binaryPath string) *MailHog {
	return &MailHog{
		binaryPath: binaryPath,
	}
}

// Start starts the MailHog process.
func (m *MailHog) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.IsRunning() {
		return nil
	}

	exe := filepath.Join(m.binaryPath, "mailhog.exe")
	if _, err := os.Stat(exe); err != nil {
		return fmt.Errorf("mailhog binary not found: %w", err)
	}

	cmd := exec.Command(exe)
	// MailHog environment variables for configuration if needed
	// cmd.Env = append(os.Environ(), "MH_SMTP_BIND_ADDR=127.0.0.1:1025", "MH_API_BIND_ADDR=127.0.0.1:8025", "MH_UI_BIND_ADDR=127.0.0.1:8025")
	// Defaults are fine: SMTP 1025, UI 8025

	if platform.Manager.HideProcessWindow() {
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
		}
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start mailhog: %w", err)
	}

	m.cmd = cmd

	// Wait a bit to ensure it starts
	time.Sleep(1 * time.Second)

	return nil
}

// Stop stops the MailHog process.
func (m *MailHog) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.cmd != nil && m.cmd.Process != nil {
		if err := m.cmd.Process.Kill(); err != nil {
			return fmt.Errorf("failed to kill mailhog: %w", err)
		}
		m.cmd = nil
	}
	return nil
}

// IsRunning checks if MailHog is running.
func (m *MailHog) IsRunning() bool {
	return m.cmd != nil && m.cmd.Process != nil
}
