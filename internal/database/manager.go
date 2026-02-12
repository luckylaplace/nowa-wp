// Package database provides MariaDB service management and database operations.
package database

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"novawp/internal/platform"

	_ "github.com/go-sql-driver/mysql"
)

const (
	DefaultMariaDBPort = 3306
	MariaDBUser        = "root"
	MariaDBPassword    = "novawp"
)

// Manager handles global MariaDB operations.
type Manager struct {
	binaryPath string
	dataPath   string
	port       int
	cmd        *exec.Cmd
	db         *sql.DB
	mu         sync.Mutex
}

// NewManager creates a new database manager.
func NewManager(binaryPath, dataPath string) *Manager {
	return &Manager{
		binaryPath: binaryPath,
		dataPath:   dataPath,
		port:       DefaultMariaDBPort,
	}
}

// Initialize prepares the MariaDB data directory if not already initialized.
func (m *Manager) Initialize() error {
	mysqlDir := filepath.Join(m.dataPath, "mysql")

	// Check if already initialized
	if _, err := os.Stat(mysqlDir); err == nil {
		return nil // Already initialized
	}

	fmt.Println("Initializing MariaDB database...")

	// Create data directory
	if err := os.MkdirAll(m.dataPath, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Kill any lingering MariaDB processes first
	// Kill any lingering MariaDB processes first
	runSilent("taskkill", "/F", "/IM", "mariadbd.exe")
	runSilent("taskkill", "/F", "/IM", "mysqld.exe")
	time.Sleep(500 * time.Millisecond)

	// Find the install binary
	installDB := filepath.Join(m.binaryPath, "bin", "mariadb-install-db.exe")
	if _, err := os.Stat(installDB); os.IsNotExist(err) {
		installDB = filepath.Join(m.binaryPath, "bin", "mysql_install_db.exe")
	}

	fmt.Printf("Using MariaDB installer: %s\n", installDB)

	// Method 1: Try with --service flag (better Windows support)
	cmd := exec.Command(installDB,
		fmt.Sprintf("--datadir=%s", m.dataPath),
		"--service=NovaWP_MariaDB",
	)
	cmd.Dir = filepath.Dir(installDB)
	// Set environment to help with Windows issues
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("MYSQL_HOME=%s", m.binaryPath),
	)
	if platform.Manager.HideProcessWindow() {
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("MariaDB install (method 1) failed: %s\n", string(output))

		// Method 2: Clean up and try without --service flag
		os.RemoveAll(m.dataPath)
		os.MkdirAll(m.dataPath, 0755)

		cmd = exec.Command(installDB,
			fmt.Sprintf("--datadir=%s", m.dataPath),
		)
		cmd.Dir = filepath.Dir(installDB)
		cmd.Env = append(os.Environ(),
			fmt.Sprintf("MYSQL_HOME=%s", m.binaryPath),
		)
		if platform.Manager.HideProcessWindow() {
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		}

		output, err = cmd.CombinedOutput()
		if err != nil {
			fmt.Printf("MariaDB install (method 2) failed: %s\n", string(output))

			// Method 3: Last resort - copy default data directory if available
			defaultDataDir := filepath.Join(m.binaryPath, "data")
			if _, statErr := os.Stat(defaultDataDir); statErr == nil {
				fmt.Println("Copying default MariaDB data directory...")
				os.RemoveAll(m.dataPath)
				if copyErr := copyDir(defaultDataDir, m.dataPath); copyErr != nil {
					return fmt.Errorf("all initialization methods failed. Original error: %s", string(output))
				}
				fmt.Println("MariaDB data directory copied successfully.")
				return nil
			}

			return fmt.Errorf("failed to initialize database: %s: %w", string(output), err)
		}
	}

	fmt.Println("MariaDB initialized successfully.")
	return nil
}

// copyDir recursively copies a directory
func copyDir(src, dst string) error {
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

// Start starts the MariaDB server.
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.cmd != nil && m.cmd.Process != nil {
		return nil // Already running
	}

	// PROACTIVE CLEANUP:
	// Kill any existing instances first
	runSilent("taskkill", "/F", "/IM", "mysqld.exe")
	runSilent("taskkill", "/F", "/IM", "mariadbd.exe")
	time.Sleep(500 * time.Millisecond)

	// Clean up lock/status files that might prevent startup
	// Only remove Aria logs and PID file.
	// DO NOT remove ib_logfile* as InnoDB requires them to start if data exists.
	fmt.Println("Performing proactive lock file cleanup...")
	// Force remove read-only attribute from critical files
	_ = runSilent("attrib", "-r", filepath.Join(m.dataPath, "ibdata1"))
	_ = runSilent("attrib", "-r", filepath.Join(m.dataPath, "ib_logfile*"))

	os.Remove(filepath.Join(m.dataPath, "aria_log_control"))
	os.Remove(filepath.Join(m.dataPath, "mariadb.pid"))

	// Also remove any aria_log.* files as they can be corrupted
	// These are safe to delete as they are re-created
	files, _ := filepath.Glob(filepath.Join(m.dataPath, "aria_log.*"))
	for _, f := range files {
		os.Remove(f)
	}

	// Check for mariadbd.exe first (new binary name)
	mysqld := filepath.Join(m.binaryPath, "bin", "mariadbd.exe")
	if _, err := os.Stat(mysqld); err != nil {
		mysqld = filepath.Join(m.binaryPath, "bin", "mysqld.exe")
	}

	fmt.Printf("Starting MariaDB: %s\n", mysqld)

	m.cmd = exec.Command(mysqld,
		"--no-defaults", // CRITICAL: Ignore any my.ini that might have skip-grant-tables
		fmt.Sprintf("--datadir=%s", m.dataPath),
		fmt.Sprintf("--port=%d", m.port),
		"--console",
	)

	// Add MYSQL_HOME to env - critical for some Windows installs
	m.cmd.Env = append(os.Environ(), fmt.Sprintf("MYSQL_HOME=%s", m.binaryPath))

	// Capture output for debugging startup failures
	var outputBuf bytes.Buffer
	m.cmd.Stdout = &outputBuf
	m.cmd.Stderr = &outputBuf

	if platform.Manager.HideProcessWindow() {
		m.cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
		}
	}
	m.cmd.Dir = filepath.Dir(mysqld)

	if err := m.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start MariaDB process: %w", err)
	}

	// Wait for MariaDB to be ready
	// If it fails even after proactive cleanup, the retry logic in waitForReady handles it
	if err := m.waitForReady(&outputBuf); err != nil {
		output := outputBuf.String()
		fmt.Printf("MariaDB Startup Failed Output:\n%s\n", output)
		return err
	}

	return nil
}

// isCorruptionError checks if the output contains known corruption signatures
func isCorruptionError(output string) bool {
	signatures := []string{
		"Aria recovery failed",
		"Plugin 'Aria' registration as a STORAGE ENGINE failed",
		"Operating system error number 32", // File locked
		"The error means that another program is using InnoDB's files",
		"Unknown storage engine 'Aria'",
	}

	for _, sig := range signatures {
		if bytes.Contains([]byte(output), []byte(sig)) {
			return true
		}
	}
	return false
}

// waitForReady waits for MariaDB to be ready to accept connections.
func (m *Manager) waitForReady(outputBuf *bytes.Buffer) error {
	// Watch for premature exit
	exitChan := make(chan error, 1)
	go func() {
		exitChan <- m.cmd.Wait()
	}()

	// Try connecting with configured password
	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:%d)/", MariaDBUser, MariaDBPassword, m.port)

	for i := 0; i < 40; i++ { // Wait up to 20 seconds
		// Check if process is still alive
		select {
		case err := <-exitChan:
			return fmt.Errorf("MariaDB process exited unexpectedly (code: %v)", err)
		default:
			// Process is running, continue trying to connect
		}

		db, err := sql.Open("mysql", dsn)
		if err == nil {
			if err = db.Ping(); err == nil {
				m.db = db
				return nil
			}
			db.Close()
		}

		// Try connecting with empty password (initial setup)
		dsnEmpty := fmt.Sprintf("%s:@tcp(127.0.0.1:%d)/", MariaDBUser, m.port)
		dbEmpty, err := sql.Open("mysql", dsnEmpty)
		if err == nil {
			if err = dbEmpty.Ping(); err == nil {
				// Connected with empty password, set configured password
				fmt.Println("MariaDB started with empty password, securing...")
				_, err := dbEmpty.Exec(fmt.Sprintf("ALTER USER '%s'@'localhost' IDENTIFIED BY '%s'", MariaDBUser, MariaDBPassword))
				if err != nil {
					// Try old MySQL syntax if ALTER USER fails
					_, err = dbEmpty.Exec(fmt.Sprintf("SET PASSWORD FOR '%s'@'localhost' = PASSWORD('%s')", MariaDBUser, MariaDBPassword))
				}

				if err != nil {
					fmt.Printf("Warning: failed to set root password: %v\n", err)
				} else {
					_, _ = dbEmpty.Exec("FLUSH PRIVILEGES")
					fmt.Println("MariaDB root password set.")
				}
				dbEmpty.Close()

				// Retry main loop immediately to connect with new password
				continue
			}
			dbEmpty.Close()
		}

		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("MariaDB failed to start within timeout. Output: %s", outputBuf.String())
}

// Stop stops the MariaDB server gracefully.
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 1. Try Graceful Shutdown via SQL
	if m.db != nil {
		fmt.Println("Attempting graceful MariaDB shutdown via SQL...")
		// Execute SHUTDOWN command.
		// Note: This requires SHUTDOWN privilege, which root has.
		// The command might return an error because the connection closes immediately, we ignore it.
		_, _ = m.db.Exec("SHUTDOWN")
		m.db.Close()
		m.db = nil
	}

	if m.cmd == nil || m.cmd.Process == nil {
		return nil
	}

	// Wait for process to exit naturally (max 5 seconds)
	done := make(chan error, 1)
	go func() {
		done <- m.cmd.Wait()
	}()

	select {
	case <-done:
		fmt.Println("MariaDB shut down gracefully.")
		m.cmd = nil
		return nil
	case <-time.After(5 * time.Second):
		fmt.Println("MariaDB did not shut down gracefully. Forcing kill...")
		// 2. Force Kill if graceful failed
		killCmd := exec.Command("taskkill", "/PID", fmt.Sprintf("%d", m.cmd.Process.Pid), "/T", "/F")
		killCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = killCmd.Run()
	}

	m.cmd = nil
	return nil
}

// IsRunning checks if MariaDB is running.
func (m *Manager) IsRunning() bool {
	if m.db == nil {
		return false
	}
	return m.db.Ping() == nil
}

// CreateDatabase creates a new database for a project.
func (m *Manager) CreateDatabase(name string) error {
	if m.db == nil {
		return fmt.Errorf("MariaDB is not running")
	}

	_, err := m.db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", name))
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	return nil
}

// EnsureUser ensures a database user exists with the given password and privileges.
func (m *Manager) EnsureUser(dbName, username, password string) error {
	if m.db == nil {
		return fmt.Errorf("MariaDB is not running")
	}

	// 1. Create user if not exists
	_, err := m.db.Exec(fmt.Sprintf("CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s'", username, password))
	if err != nil {
		return fmt.Errorf("failed to ensure user exists: %w", err)
	}

	// 2. Ensure password is correct (in case user existed with different pass)
	_, err = m.db.Exec(fmt.Sprintf("ALTER USER '%s'@'localhost' IDENTIFIED BY '%s'", username, password))
	if err != nil {
		return fmt.Errorf("failed to update user password: %w", err)
	}

	// 3. Grant privileges
	_, err = m.db.Exec(fmt.Sprintf("GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'localhost'", dbName, username))
	if err != nil {
		return fmt.Errorf("failed to grant privileges: %w", err)
	}

	_, err = m.db.Exec("FLUSH PRIVILEGES")
	if err != nil {
		return fmt.Errorf("failed to flush privileges: %w", err)
	}

	return nil
}

// CreateUser creates a database user with a random password.
func (m *Manager) CreateUser(dbName, username string) (string, error) {
	password := generatePassword(16)
	if err := m.EnsureUser(dbName, username, password); err != nil {
		return "", err
	}
	return password, nil
}

// DropDatabase drops a database.
func (m *Manager) DropDatabase(name string) error {
	if m.db == nil {
		return fmt.Errorf("MariaDB is not running")
	}

	_, err := m.db.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", name))
	return err
}

// DropUser drops a database user.
func (m *Manager) DropUser(username string) error {
	if m.db == nil {
		return fmt.Errorf("MariaDB is not running")
	}

	_, err := m.db.Exec(fmt.Sprintf("DROP USER IF EXISTS '%s'@'localhost'", username))
	return err
}

// ListDatabases returns all NovaWP-managed databases.
func (m *Manager) ListDatabases() ([]string, error) {
	if m.db == nil {
		return nil, fmt.Errorf("MariaDB is not running")
	}

	rows, err := m.db.Query("SHOW DATABASES")
	if err != nil {
		return nil, fmt.Errorf("failed to list databases: %w", err)
	}
	defer rows.Close()

	var databases []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			continue
		}
		// Skip system databases
		if name != "information_schema" && name != "mysql" && name != "performance_schema" && name != "sys" {
			databases = append(databases, name)
		}
	}

	return databases, nil
}

// generatePassword generates a random password.
func generatePassword(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// runSilent runs a command without opening a window on Windows.
func runSilent(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

// GetPort returns the MariaDB port.
func (m *Manager) GetPort() int {
	return m.port
}
