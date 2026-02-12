// Package service provides service management for NovaWP.
// It handles starting, stopping, and monitoring PHP, Nginx, and MariaDB processes.
package service

import (
	"context"
	"fmt"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"novawp/internal/platform"

	"golang.org/x/sys/windows"
)

// ServiceType represents the type of service.
type ServiceType string

const (
	ServicePHP     ServiceType = "php"
	ServiceNginx   ServiceType = "nginx"
	ServiceMariaDB ServiceType = "mariadb"
)

// ServiceStatus represents the current status of a service.
type ServiceStatus string

const (
	StatusStopped  ServiceStatus = "stopped"
	StatusStarting ServiceStatus = "starting"
	StatusRunning  ServiceStatus = "running"
	StatusStopping ServiceStatus = "stopping"
	StatusError    ServiceStatus = "error"
)

// ProcessInfo holds information about a running process.
type ProcessInfo struct {
	PID       int
	Cmd       *exec.Cmd
	StartTime time.Time
	Status    ServiceStatus
	Port      int
}

// Supervisor manages all child processes and ensures cleanup on exit.
// It uses Windows Job Objects to automatically terminate all child processes
// when the parent (NovaWP) exits, even if it crashes.
type Supervisor struct {
	mu        sync.RWMutex
	processes map[string]*ProcessInfo
	jobHandle windows.Handle
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewSupervisor creates a new process supervisor.
func NewSupervisor() (*Supervisor, error) {
	jobHandle, err := platform.CreateJobObject()
	if err != nil {
		return nil, fmt.Errorf("failed to create job object: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Supervisor{
		processes: make(map[string]*ProcessInfo),
		jobHandle: jobHandle,
		ctx:       ctx,
		cancel:    cancel,
	}, nil
}

// StartProcess starts a new process and registers it with the supervisor.
func (s *Supervisor) StartProcess(name string, cmd *exec.Cmd, port int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if already running
	if info, exists := s.processes[name]; exists && info.Status == StatusRunning {
		return fmt.Errorf("process %s is already running", name)
	}

	// Hide the window on Windows
	if platform.Manager.HideProcessWindow() {
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
		}
	}

	// Start the process
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start process %s: %w", name, err)
	}

	// Assign to job object (Windows)
	if s.jobHandle != 0 {
		// Get actual process handle
		procHandle, err := windows.OpenProcess(windows.PROCESS_ALL_ACCESS, false, uint32(cmd.Process.Pid))
		if err == nil {
			_ = platform.AssignProcessToJob(s.jobHandle, procHandle)
			windows.CloseHandle(procHandle)
		}
	}

	// Register the process
	s.processes[name] = &ProcessInfo{
		PID:       cmd.Process.Pid,
		Cmd:       cmd,
		StartTime: time.Now(),
		Status:    StatusRunning,
		Port:      port,
	}

	// Monitor the process in background
	go s.monitorProcess(name, cmd)

	return nil
}

// monitorProcess watches a process and updates its status when it exits.
func (s *Supervisor) monitorProcess(name string, cmd *exec.Cmd) {
	cmd.Wait()

	s.mu.Lock()
	defer s.mu.Unlock()

	if info, exists := s.processes[name]; exists {
		info.Status = StatusStopped
	}
}

// StopProcess stops a running process gracefully.
func (s *Supervisor) StopProcess(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	info, exists := s.processes[name]
	if !exists {
		return fmt.Errorf("process %s not found", name)
	}

	if info.Status != StatusRunning {
		return nil
	}

	info.Status = StatusStopping

	// Try graceful shutdown first
	if info.Cmd.Process != nil {
		// On Windows, we can't send SIGTERM, so we use taskkill
		killCmd := exec.Command("taskkill", "/PID", fmt.Sprintf("%d", info.PID), "/T")
		killCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		killCmd.Run()

		// Wait a bit for graceful shutdown
		done := make(chan error)
		go func() {
			done <- info.Cmd.Wait()
		}()

		select {
		case <-done:
			// Process exited gracefully
		case <-time.After(5 * time.Second):
			// Force kill
			killCmd := exec.Command("taskkill", "/PID", fmt.Sprintf("%d", info.PID), "/T", "/F")
			killCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			killCmd.Run()
		}
	}

	info.Status = StatusStopped
	return nil
}

// GetStatus returns the status of a process.
func (s *Supervisor) GetStatus(name string) ServiceStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if info, exists := s.processes[name]; exists {
		return info.Status
	}
	return StatusStopped
}

// GetAllStatus returns the status of all registered processes.
func (s *Supervisor) GetAllStatus() map[string]ServiceStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status := make(map[string]ServiceStatus)
	for name, info := range s.processes {
		status[name] = info.Status
	}
	return status
}

// StopAll stops all running processes.
func (s *Supervisor) StopAll() {
	s.mu.RLock()
	names := make([]string, 0, len(s.processes))
	for name := range s.processes {
		names = append(names, name)
	}
	s.mu.RUnlock()

	for _, name := range names {
		s.StopProcess(name)
	}
}

// Shutdown stops all processes and releases resources.
func (s *Supervisor) Shutdown() {
	s.cancel()
	s.StopAll()

	if s.jobHandle != 0 {
		windows.CloseHandle(s.jobHandle)
	}
}
