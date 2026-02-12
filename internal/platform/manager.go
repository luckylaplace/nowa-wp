// Package platform provides OS-specific abstractions for NovaWP.
// This allows the core application to work across Windows, macOS, and Linux
// without platform-specific code scattered throughout the codebase.
package platform

// OSManager defines the interface for OS-specific operations.
// Each platform (Windows, Darwin, Linux) implements this interface.
type OSManager interface {
	// GetHostsPath returns the path to the system hosts file.
	// Windows: C:\Windows\System32\drivers\etc\hosts
	// Unix:    /etc/hosts
	GetHostsPath() string

	// GetDefaultDataPath returns the base path for NovaWP data.
	// This is where binaries, projects, and configs are stored.
	GetDefaultDataPath() string

	// IsAdmin checks if the current process has administrator/root privileges.
	IsAdmin() bool

	// SetFirewallRule adds a firewall rule to allow incoming connections.
	// name: Rule name for identification
	// port: Port number to allow
	// exe:  Path to the executable (optional, for process-specific rules)
	SetFirewallRule(name string, port int, exe string) error

	// RemoveFirewallRule removes a previously created firewall rule.
	RemoveFirewallRule(name string) error

	// GetPHPSocketType returns the socket type for PHP-FPM communication.
	// Windows uses TCP ("tcp"), Unix can use Unix sockets ("unix").
	GetPHPSocketType() string

	// HideProcessWindow returns true if process windows should be hidden.
	// On Windows, this prevents CMD windows from appearing.
	HideProcessWindow() bool

	// KillProcessByName forcefully kills a process by its image name (e.g., "php-cgi.exe").
	KillProcessByName(name string) error
}

// Manager is the current platform's OSManager implementation.
// It is initialized at package load time based on the runtime OS.
var Manager OSManager
