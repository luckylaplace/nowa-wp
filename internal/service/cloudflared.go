package service

import (
	"bufio"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"novawp/internal/platform"
)

// Cloudflared represents a Cloudflare Tunnel service instance.
type Cloudflared struct {
	binaryPath string
	cmd        *exec.Cmd
	mu         sync.Mutex
	publicURL  string
}

// NewCloudflared creates a new Cloudflared service.
func NewCloudflared(binaryPath string) *Cloudflared {
	return &Cloudflared{
		binaryPath: binaryPath,
	}
}

// Start starts a Cloudflare Tunnel for the given port.
func (c *Cloudflared) Start(port int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.IsRunning() {
		return c.publicURL, nil // Already running
	}

	cfExe := filepath.Join(c.binaryPath, "cloudflared.exe")

	// Command: cloudflared tunnel --url http://localhost:PORT
	cmd := exec.Command(cfExe, "tunnel", "--url", fmt.Sprintf("http://localhost:%d", port))

	// Hide window
	if platform.Manager.HideProcessWindow() {
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
		}
	}

	// Capture both stdout and stderr
	// combine output
	cmd.Stdout = nil
	stderr, err := cmd.StderrPipe() // Cloudflared usually logs to stderr
	if err != nil {
		return "", fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start cloudflared: %w", err)
	}

	// Force a small delay to ensure process is up
	time.Sleep(500 * time.Millisecond)
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		return "", fmt.Errorf("cloudflared exited immediately")
	}

	c.cmd = cmd

	// Parse URL from logs (async)
	urlChan := make(chan string)
	errChan := make(chan error)

	var logBuffer []string

	go func() {
		scanner := bufio.NewScanner(stderr)
		found := false
		for scanner.Scan() {
			line := scanner.Text()
			logBuffer = append(logBuffer, line)
			if len(logBuffer) > 20 {
				logBuffer = logBuffer[1:]
			} // Keep last 20 lines
			fmt.Println("[Cloudflared]", line) // Debug output

			// Look for: https://<random>.trycloudflare.com
			if strings.Contains(line, ".trycloudflare.com") {
				// Extract URL
				parts := strings.Fields(line)
				for _, p := range parts {
					if strings.Contains(p, ".trycloudflare.com") && strings.HasPrefix(p, "https://") {
						urlChan <- p
						found = true
						break
					}
				}
			}
			if found {
				break
			}
		}
		if !found {
			logs := strings.Join(logBuffer, "\n")
			// If process exited or stream ended without URL
			errChan <- fmt.Errorf("process exited without URL. Logs:\n%s", logs)
		}
	}()

	// Wait for URL or Timeout
	select {
	case url := <-urlChan:
		c.publicURL = url
		return url, nil
	case err := <-errChan:
		c.stopInternal()
		return "", err
	case <-time.After(30 * time.Second):
		c.stopInternal()
		logs := strings.Join(logBuffer, "\n")
		return "", fmt.Errorf("timeout waiting for tunnel URL. Last logs:\n%s", logs)
	}
}

// Stop stops the tunnel.
func (c *Cloudflared) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopInternal()
}

func (c *Cloudflared) stopInternal() {
	if c.cmd != nil && c.cmd.Process != nil {
		killCmd := exec.Command("taskkill", "/PID", fmt.Sprintf("%d", c.cmd.Process.Pid), "/T", "/F")
		killCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = killCmd.Run()
		c.cmd.Process.Kill()
	}
	c.cmd = nil
	c.publicURL = ""
}

// IsRunning checks if running.
func (c *Cloudflared) IsRunning() bool {
	return c.cmd != nil && c.cmd.ProcessState == nil
}

// GetPublicURL returns the URL.
func (c *Cloudflared) GetPublicURL() string {
	return c.publicURL
}
