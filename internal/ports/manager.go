// Package ports provides port management for NovaWP services.
// It handles finding available ports and detecting conflicts.
package ports

import (
	"fmt"
	"net"
	"sync"
)

// Default port ranges
const (
	DefaultNginxPort    = 80
	DefaultNginxAltPort = 8080
	DefaultMariaDBPort  = 3306
	DefaultPHPFPMStart  = 9000

	// Port range for automatic assignment
	PortRangeStart = 8000
	PortRangeEnd   = 9999
)

// PortConflict represents a port conflict with another service.
type PortConflict struct {
	Port        int
	ServiceName string
	CanDisable  bool
	Message     string
}

// Manager handles port allocation and conflict detection.
type Manager struct {
	mu             sync.RWMutex
	allocatedPorts map[string]int // project:service -> port
}

// NewManager creates a new port manager.
func NewManager() *Manager {
	return &Manager{
		allocatedPorts: make(map[string]int),
	}
}

// IsPortAvailable checks if a port is available for use.
func (m *Manager) IsPortAvailable(port int) bool {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

// FindAvailablePort finds the next available port starting from the given port.
func (m *Manager) FindAvailablePort(startPort int) int {
	for port := startPort; port <= PortRangeEnd; port++ {
		if m.IsPortAvailable(port) {
			return port
		}
	}
	return 0 // No available port found
}

// AllocatePort allocates a port for a project's service.
func (m *Manager) AllocatePort(project, service string, preferredPort int) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := fmt.Sprintf("%s:%s", project, service)

	// Check if already allocated
	if port, exists := m.allocatedPorts[key]; exists {
		return port
	}

	// Try preferred port first
	if preferredPort > 0 && m.IsPortAvailable(preferredPort) {
		m.allocatedPorts[key] = preferredPort
		return preferredPort
	}

	// Find an available port
	var startPort int
	switch service {
	case "nginx":
		startPort = DefaultNginxAltPort
	case "php":
		startPort = DefaultPHPFPMStart
	default:
		startPort = PortRangeStart
	}

	port := m.FindAvailablePort(startPort)
	if port > 0 {
		m.allocatedPorts[key] = port
	}

	return port
}

// ReleasePort releases a port allocation for a project's service.
func (m *Manager) ReleasePort(project, service string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := fmt.Sprintf("%s:%s", project, service)
	delete(m.allocatedPorts, key)
}

// GetAllocatedPort returns the allocated port for a project's service.
func (m *Manager) GetAllocatedPort(project, service string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := fmt.Sprintf("%s:%s", project, service)
	return m.allocatedPorts[key]
}

// CheckPort80Conflict checks if port 80 is in use by IIS or other services.
func (m *Manager) CheckPort80Conflict() *PortConflict {
	if m.IsPortAvailable(80) {
		return nil
	}

	return &PortConflict{
		Port:        80,
		ServiceName: "IIS/HTTP.sys",
		CanDisable:  true,
		Message:     "Port 80 başka bir servis tarafından kullanılıyor (muhtemelen IIS). Port 8080 kullanılacak.",
	}
}

// CheckPort443Conflict checks if port 443 is in use.
func (m *Manager) CheckPort443Conflict() *PortConflict {
	if m.IsPortAvailable(443) {
		return nil
	}

	return &PortConflict{
		Port:        443,
		ServiceName: "IIS/HTTP.sys",
		CanDisable:  true,
		Message:     "Port 443 başka bir servis tarafından kullanılıyor.",
	}
}

// CheckMariaDBConflict checks if MariaDB port is in use.
func (m *Manager) CheckMariaDBConflict() *PortConflict {
	if m.IsPortAvailable(DefaultMariaDBPort) {
		return nil
	}

	return &PortConflict{
		Port:        DefaultMariaDBPort,
		ServiceName: "MySQL/MariaDB",
		CanDisable:  false,
		Message:     "Port 3306 başka bir MySQL/MariaDB instance tarafından kullanılıyor.",
	}
}

// GetAllConflicts returns all detected port conflicts.
func (m *Manager) GetAllConflicts() []*PortConflict {
	var conflicts []*PortConflict

	if c := m.CheckPort80Conflict(); c != nil {
		conflicts = append(conflicts, c)
	}
	if c := m.CheckPort443Conflict(); c != nil {
		conflicts = append(conflicts, c)
	}
	if c := m.CheckMariaDBConflict(); c != nil {
		conflicts = append(conflicts, c)
	}

	return conflicts
}

// ReleaseProjectPorts releases all ports for a project.
func (m *Manager) ReleaseProjectPorts(project string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for key := range m.allocatedPorts {
		// Check if key starts with project name
		if len(key) > len(project) && key[:len(project)+1] == project+":" {
			delete(m.allocatedPorts, key)
		}
	}
}
