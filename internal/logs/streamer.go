// Package logs provides real-time log streaming for NovaWP.
package logs

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogEntry represents a single log entry.
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
}

// LogCallback is called when a new log line is received.
type LogCallback func(entry LogEntry)

// Streamer handles real-time log streaming.
type Streamer struct {
	mu       sync.Mutex
	watchers map[string]context.CancelFunc
}

// NewStreamer creates a new log streamer.
func NewStreamer() *Streamer {
	return &Streamer{
		watchers: make(map[string]context.CancelFunc),
	}
}

// StartWatching starts watching a log file for changes.
func (s *Streamer) StartWatching(projectName, service, logPath string, callback LogCallback) error {
	key := projectName + ":" + service

	s.mu.Lock()
	// Cancel existing watcher if any
	if cancel, exists := s.watchers[key]; exists {
		cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.watchers[key] = cancel
	s.mu.Unlock()

	go s.watchFile(ctx, service, logPath, callback)
	return nil
}

// StopWatching stops watching a log file.
func (s *Streamer) StopWatching(projectName, service string) {
	key := projectName + ":" + service

	s.mu.Lock()
	defer s.mu.Unlock()

	if cancel, exists := s.watchers[key]; exists {
		cancel()
		delete(s.watchers, key)
	}
}

// StopAll stops all log watchers.
func (s *Streamer) StopAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for key, cancel := range s.watchers {
		cancel()
		delete(s.watchers, key)
	}
}

// watchFile watches a file for new lines.
func (s *Streamer) watchFile(ctx context.Context, service, logPath string, callback LogCallback) {
	// Wait for file to exist
	for {
		if _, err := os.Stat(logPath); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(1 * time.Second):
		}
	}

	file, err := os.Open(logPath)
	if err != nil {
		return
	}
	defer file.Close()

	// Seek to end of file
	file.Seek(0, 2)

	reader := bufio.NewReader(file)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				// Wait for new content
				time.Sleep(100 * time.Millisecond)
				continue
			}

			if len(line) > 0 {
				entry := LogEntry{
					Timestamp: time.Now(),
					Service:   service,
					Level:     detectLogLevel(line),
					Message:   line,
				}
				callback(entry)
			}
		}
	}
}

// GetRecentLogs reads the most recent lines from a log file.
func (s *Streamer) GetRecentLogs(logPath string, lines int) ([]string, error) {
	file, err := os.Open(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	defer file.Close()

	// Simple approach: read all and return last N lines
	var allLines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		allLines = append(allLines, scanner.Text())
	}

	if len(allLines) <= lines {
		return allLines, nil
	}

	return allLines[len(allLines)-lines:], nil
}

// GetProjectLogPaths returns all log paths for a project.
func GetProjectLogPaths(dataPath, projectName string) map[string]string {
	logDir := filepath.Join(dataPath, "apps", projectName, "logs")
	return map[string]string{
		"nginx-access": filepath.Join(logDir, projectName+"-access.log"),
		"nginx-error":  filepath.Join(logDir, projectName+"-error.log"),
		"php-error":    filepath.Join(logDir, "php-error.log"),
	}
}

// detectLogLevel tries to detect the log level from a log line.
func detectLogLevel(line string) string {
	// Simple detection based on common patterns
	switch {
	case contains(line, "ERROR", "Fatal", "FATAL", "error"):
		return "error"
	case contains(line, "WARN", "Warning", "warning"):
		return "warning"
	case contains(line, "INFO", "info"):
		return "info"
	case contains(line, "DEBUG", "debug"):
		return "debug"
	default:
		return "info"
	}
}

func contains(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if len(s) >= len(sub) {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}
