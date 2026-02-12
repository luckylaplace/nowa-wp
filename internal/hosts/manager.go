// Package hosts provides hosts file management for NovaWP.
// It handles adding and removing .local domain entries.
package hosts

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"novawp/internal/platform"
)

const (
	// NovaWPMarkerStart marks the beginning of NovaWP-managed entries
	NovaWPMarkerStart = "# NovaWP Managed Entries - DO NOT EDIT MANUALLY"
	// NovaWPMarkerEnd marks the end of NovaWP-managed entries
	NovaWPMarkerEnd = "# End NovaWP Managed Entries"
)

// HostEntry represents a single host entry.
type HostEntry struct {
	IP     string
	Domain string
}

// Manager handles hosts file operations.
type Manager struct {
	mu sync.Mutex
}

// NewManager creates a new hosts manager.
func NewManager() *Manager {
	return &Manager{}
}

// AddEntry adds a domain entry to the hosts file.
func (m *Manager) AddEntry(domain string) error {
	return m.AddEntryWithIP(domain, "127.0.0.1")
}

// AddEntryWithIP adds a domain entry with a specific IP to the hosts file.
func (m *Manager) AddEntryWithIP(domain, ip string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	hostsPath := platform.Manager.GetHostsPath()

	// Read current content
	content, err := os.ReadFile(hostsPath)
	if err != nil {
		return fmt.Errorf("failed to read hosts file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	var newLines []string
	inNovaWPSection := false
	entryExists := false
	novaWPSectionFound := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == NovaWPMarkerStart {
			inNovaWPSection = true
			novaWPSectionFound = true
			newLines = append(newLines, line)
			continue
		}

		if trimmed == NovaWPMarkerEnd {
			// Add new entry before end marker if not exists
			if !entryExists {
				newLines = append(newLines, fmt.Sprintf("%s\t%s", ip, domain))
			}
			inNovaWPSection = false
			newLines = append(newLines, line)
			continue
		}

		if inNovaWPSection {
			// Check if entry already exists
			if strings.Contains(line, domain) {
				entryExists = true
			}
		}

		newLines = append(newLines, line)
	}

	// If NovaWP section doesn't exist, create it
	if !novaWPSectionFound {
		newLines = append(newLines, "")
		newLines = append(newLines, NovaWPMarkerStart)
		newLines = append(newLines, fmt.Sprintf("%s\t%s", ip, domain))
		newLines = append(newLines, NovaWPMarkerEnd)
	}

	// Write back to hosts file
	return writeHostsFile(hostsPath, strings.Join(newLines, "\n"))
}

// RemoveEntry removes a domain entry from the hosts file.
func (m *Manager) RemoveEntry(domain string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	hostsPath := platform.Manager.GetHostsPath()

	content, err := os.ReadFile(hostsPath)
	if err != nil {
		return fmt.Errorf("failed to read hosts file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	var newLines []string
	inNovaWPSection := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == NovaWPMarkerStart {
			inNovaWPSection = true
			newLines = append(newLines, line)
			continue
		}

		if trimmed == NovaWPMarkerEnd {
			inNovaWPSection = false
			newLines = append(newLines, line)
			continue
		}

		// Skip the line if it contains the domain (in NovaWP section)
		if inNovaWPSection && strings.Contains(line, domain) {
			continue
		}

		newLines = append(newLines, line)
	}

	return writeHostsFile(hostsPath, strings.Join(newLines, "\n"))
}

// ListManagedEntries returns all NovaWP-managed entries.
func (m *Manager) ListManagedEntries() ([]HostEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	hostsPath := platform.Manager.GetHostsPath()

	file, err := os.Open(hostsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open hosts file: %w", err)
	}
	defer file.Close()

	var entries []HostEntry
	inNovaWPSection := false
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if trimmed == NovaWPMarkerStart {
			inNovaWPSection = true
			continue
		}

		if trimmed == NovaWPMarkerEnd {
			inNovaWPSection = false
			continue
		}

		if inNovaWPSection && len(trimmed) > 0 && !strings.HasPrefix(trimmed, "#") {
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				entries = append(entries, HostEntry{
					IP:     parts[0],
					Domain: parts[1],
				})
			}
		}
	}

	return entries, scanner.Err()
}

// EntryExists checks if a domain entry exists in the hosts file.
func (m *Manager) EntryExists(domain string) (bool, error) {
	entries, err := m.ListManagedEntries()
	if err != nil {
		return false, err
	}

	for _, entry := range entries {
		if entry.Domain == domain {
			return true, nil
		}
	}

	return false, nil
}

// CleanupEntries removes all NovaWP-managed entries from the hosts file.
func (m *Manager) CleanupEntries() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	hostsPath := platform.Manager.GetHostsPath()

	content, err := os.ReadFile(hostsPath)
	if err != nil {
		return fmt.Errorf("failed to read hosts file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	var newLines []string
	inNovaWPSection := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == NovaWPMarkerStart {
			inNovaWPSection = true
			continue
		}

		if trimmed == NovaWPMarkerEnd {
			inNovaWPSection = false
			continue
		}

		if !inNovaWPSection {
			newLines = append(newLines, line)
		}
	}

	return writeHostsFile(hostsPath, strings.Join(newLines, "\n"))
}

// writeHostsFile attempts to write to hosts file directly, falls back to elevated write.
func writeHostsFile(hostsPath, content string) error {
	// Try direct write first (fast, no UAC)
	err := os.WriteFile(hostsPath, []byte(content), 0644)
	if err == nil {
		return nil
	}

	// Direct write failed (permission denied) — use elevated PowerShell
	fmt.Printf("Direct hosts write failed, attempting elevated write: %v\n", err)
	return writeHostsElevated(hostsPath, content)
}

// writeHostsElevated writes content to hosts file using admin PowerShell.
func writeHostsElevated(hostsPath, content string) error {
	// Write content to a temp file first
	tempFile, err := os.CreateTemp("", "novawp-hosts-*.txt")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tempPath := tempFile.Name()

	if _, err := tempFile.WriteString(content); err != nil {
		tempFile.Close()
		os.Remove(tempPath)
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	tempFile.Close()

	// Use PowerShell Start-Process -Verb RunAs to copy temp file to hosts
	// This triggers a single UAC prompt
	psCmd := fmt.Sprintf(
		`Start-Process -FilePath powershell -Verb RunAs -Wait -WindowStyle Hidden -ArgumentList '-NoProfile','-Command',"Copy-Item -Path '%s' -Destination '%s' -Force"`,
		filepath.ToSlash(tempPath),
		filepath.ToSlash(hostsPath),
	)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psCmd)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	output, err := cmd.CombinedOutput()

	// Clean up temp file
	os.Remove(tempPath)

	if err != nil {
		return fmt.Errorf("elevated hosts write failed: %s: %w", string(output), err)
	}

	return nil
}
