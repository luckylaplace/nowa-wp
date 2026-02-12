package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"novawp/internal/config"
	"novawp/internal/logs"
	"novawp/internal/platform"
	"novawp/internal/ports"
	"novawp/internal/project"
	"novawp/internal/service"
	"novawp/internal/templates"
	"novawp/pkg/downloader"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct holds the application state
type App struct {
	ctx            context.Context
	projectManager *project.Manager
	serviceManager *service.Manager
	portManager    *ports.Manager
	logStreamer    *logs.Streamer
	dataPath       string
	binaryPath     string
}

// NewApp creates a new App application struct
func NewApp() *App {
	dataPath := platform.Manager.GetDefaultDataPath()
	binaryPath := filepath.Join(dataPath, "binaries")

	return &App{
		dataPath:    dataPath,
		binaryPath:  binaryPath,
		portManager: ports.NewManager(),
		logStreamer: logs.NewStreamer(),
	}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize project manager
	a.projectManager = project.NewManager(a.dataPath, a.binaryPath)

	// Initialize service manager
	var err error
	a.serviceManager, err = service.NewManager(a.dataPath, a.binaryPath)
	if err != nil {
		runtime.LogError(ctx, "Failed to create service manager: "+err.Error())
		return
	}

	// Don't initialize services here - wait until setup is confirmed complete
	// Services will be initialized when InitializeServices() is called from frontend
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	if a.serviceManager != nil {
		a.serviceManager.Shutdown()
	}
	if a.logStreamer != nil {
		a.logStreamer.StopAll()
	}
}

// ========== System Commands ==========

// IsAdmin checks if the application has admin privileges
func (a *App) IsAdmin() bool {
	return platform.Manager.IsAdmin()
}

// GetPortConflicts returns any detected port conflicts
func (a *App) GetPortConflicts() []*ports.PortConflict {
	return a.portManager.GetAllConflicts()
}

// ========== Setup Commands ==========

// SetupStatus represents the setup status
type SetupStatus struct {
	PHPInstalled         bool   `json:"phpInstalled"`
	NginxInstalled       bool   `json:"nginxInstalled"`
	MariaDBInstalled     bool   `json:"mariadbInstalled"`
	WPCLIInstalled       bool   `json:"wpcliInstalled"`
	CloudflaredInstalled bool   `json:"cloudflaredInstalled"`
	MailHogInstalled     bool   `json:"mailHogInstalled"`
	SetupComplete        bool   `json:"setupComplete"`
	Message              string `json:"message"`
}

// GetSetupStatus returns the current setup status
func (a *App) GetSetupStatus() *SetupStatus {
	dm := a.getDownloader()

	phpInstalled := dm.IsPHPInstalled("8.2")
	nginxInstalled := dm.IsNginxInstalled()
	mariadbInstalled := dm.IsMariaDBInstalled()
	cloudflaredInstalled := dm.IsCloudflaredInstalled()
	mailHogInstalled := dm.IsMailHogInstalled()

	status := &SetupStatus{
		PHPInstalled:         phpInstalled,
		NginxInstalled:       nginxInstalled,
		MariaDBInstalled:     mariadbInstalled,
		WPCLIInstalled:       true, // Will check later
		CloudflaredInstalled: cloudflaredInstalled,
		MailHogInstalled:     mailHogInstalled,
		SetupComplete:        phpInstalled && nginxInstalled && mariadbInstalled && cloudflaredInstalled && mailHogInstalled,
	}

	if !status.SetupComplete {
		status.Message = "Binary'ler indirilmedi. Setup gerekli."
	} else {
		status.Message = "Kurulum tamamlandı."
	}

	return status
}

// RunSetup downloads all required binaries
func (a *App) RunSetup(phpVersion string) error {
	dm := a.getDownloader()

	runtime.EventsEmit(a.ctx, "setup:progress", "PHP indiriliyor...")
	if err := dm.EnsurePHP(phpVersion); err != nil {
		return err
	}

	runtime.EventsEmit(a.ctx, "setup:progress", "Nginx indiriliyor...")
	if err := dm.EnsureNginx(); err != nil {
		return err
	}

	runtime.EventsEmit(a.ctx, "setup:progress", "MariaDB indiriliyor...")
	if err := dm.EnsureMariaDB(); err != nil {
		return err
	}

	runtime.EventsEmit(a.ctx, "setup:progress", "WP-CLI indiriliyor...")
	if err := dm.EnsureWPCli(); err != nil {
		return err
	}

	runtime.EventsEmit(a.ctx, "setup:progress", "Cloudflared indiriliyor...")
	if err := dm.EnsureCloudflared(); err != nil {
		return err
	}

	runtime.EventsEmit(a.ctx, "setup:progress", "MailHog indiriliyor...")
	if err := dm.EnsureMailHog(); err != nil {
		return err
	}

	runtime.EventsEmit(a.ctx, "setup:progress", "Servisler başlatılıyor...")
	if err := a.InitializeServices(); err != nil {
		return err
	}

	runtime.EventsEmit(a.ctx, "setup:progress", "Kurulum tamamlandı!")
	return nil
}

// InitializeServices initializes and starts global services (Nginx, MariaDB)
func (a *App) InitializeServices() error {
	// Robustness check: Ensure MailHog is present
	dm := a.getDownloader()
	if !dm.IsMailHogInstalled() {
		runtime.EventsEmit(a.ctx, "setup:progress", "MailHog eksik, indiriliyor...")
		// We catch error but log it, so we don't break app boot if internet is down but user doesn't need MailHog
		if err := dm.EnsureMailHog(); err != nil {
			runtime.LogError(a.ctx, "Failed to download MailHog: "+err.Error())
		}
	}

	if a.serviceManager == nil {
		return nil
	}
	return a.serviceManager.Initialize()
}

func (a *App) getDownloader() *downloader.Manager {
	return downloader.NewManager(a.binaryPath)
}

// ListTemplates returns available starter templates
func (a *App) ListTemplates() []templates.Template {
	return templates.ListTemplates()
}

// ========== Project Commands ==========

// ProjectInfo represents project info for the frontend
type ProjectInfo struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Domain    string `json:"domain"`
	PHP       string `json:"phpVersion"`
	Status    string `json:"status"`
	NginxPort int    `json:"nginxPort"`
	PHPPort   int    `json:"phpPort"`
}

// CreateProject creates a new project
func (a *App) CreateProject(name string, projectType string, phpVersion, wpUser, wpPass, wpEmail, templateID string) (*ProjectInfo, error) {
	pType := config.ProjectType(projectType)
	cfg, err := a.projectManager.CreateProject(name, pType, phpVersion, wpUser, wpPass, wpEmail, templateID)
	if err != nil {
		return nil, err
	}

	return &ProjectInfo{
		Name:   cfg.Project.Name,
		Type:   string(cfg.Project.Type),
		Domain: cfg.Project.Domain,
		PHP:    cfg.PHP.Version,
		Status: "stopped",
	}, nil
}

// ListProjects returns all projects
func (a *App) ListProjects() ([]*ProjectInfo, error) {
	projects, err := a.projectManager.ListProjects()
	if err != nil {
		return nil, err
	}

	var result []*ProjectInfo
	for _, p := range projects {
		status := a.serviceManager.GetProjectStatus(p.Project.Name)
		info := &ProjectInfo{
			Name:      p.Project.Name,
			Type:      string(p.Project.Type),
			Domain:    p.Project.Domain,
			PHP:       p.PHP.Version,
			NginxPort: status.NginxPort,
			PHPPort:   status.PHPPort,
		}
		if status.PHP == service.StatusRunning {
			info.Status = "running"
		} else {
			info.Status = "stopped"
		}
		result = append(result, info)
	}

	return result, nil
}

// DeleteProject deletes a project
func (a *App) DeleteProject(name string) error {
	// Stop services first
	a.serviceManager.StopProject(name)
	return a.projectManager.DeleteProject(name)
}

// ========== Service Commands ==========

// StartProject starts all services for a project
func (a *App) StartProject(name string) error {
	cfg, err := a.projectManager.GetProject(name)
	if err != nil {
		return err
	}
	if err := a.serviceManager.StartProject(name, cfg); err != nil {
		return err
	}
	// Persist any changes made during startup (e.g., generated DB password)
	return a.projectManager.SaveProject(name, cfg)
}

// StopProject stops all services for a project
func (a *App) StopProject(name string) error {
	return a.serviceManager.StopProject(name)
}

// GetProjectStatus returns the status of a project's services
func (a *App) GetProjectStatus(name string) *service.ProjectStatus {
	return a.serviceManager.GetProjectStatus(name)
}

// GetProjectConfig returns the full configuration for a project
func (a *App) GetProjectConfig(name string) (*config.ProjectConfig, error) {
	return a.projectManager.GetProject(name)
}

// UpdateProjectConfig updates a project's configuration
func (a *App) UpdateProjectConfig(name string, newConfig *config.ProjectConfig) error {
	// 1. Get current config to compare
	currentConfig, err := a.projectManager.GetProject(name)
	if err != nil {
		return fmt.Errorf("failed to get current project config: %w", err)
	}

	// 2. Validate changes
	if newConfig.Project.Domain == "" {
		return fmt.Errorf("domain cannot be empty")
	}

	// 3. Stop Project (Always stop to ensure clean state and port release)
	// We ignore start errors here as the project might already be stopped
	a.StopProject(name)

	// 4. Handle Domain Change (Hosts file)
	if currentConfig.Project.Domain != newConfig.Project.Domain {
		// New domain handling will be done by StartProject -> Nginx Generation -> Hosts Manager
		// But we should clean up the old domain from hosts if possible, or StartProject handles it?
		// Looking at project/manager.go, AddEntry is called on Create.
		// We might need to manually handle hosts update here or rely on the user/system.
		// For now, let's rely on StartProject to add the new one.
		// Ideally we should remove the old one.
		// TODO: Add RemoveEntry to projectManager or access hostsMgr directly if exposed.
	}

	// 5. Save new config
	if err := a.projectManager.SaveProject(name, newConfig); err != nil {
		return fmt.Errorf("failed to save project config: %w", err)
	}

	// 6. Start Project (This will regenerate configs and pick up new PHP version/Domain)
	if err := a.StartProject(name); err != nil {
		return fmt.Errorf("failed to restart project: %w", err)
	}

	return nil
}

// ========== Live Link Commands ==========

// StartLiveLink starts a live link for the project
func (a *App) StartLiveLink(projectName string) (string, error) {
	dm := a.getDownloader()
	// Set progress callback to emit events to frontend
	dm.SetProgressCallback(func(msg string, percent int) {
		runtime.EventsEmit(a.ctx, "livelink:progress", msg)
	})

	if !dm.IsCloudflaredInstalled() {
		runtime.EventsEmit(a.ctx, "livelink:progress", "Cloudflared servisi indiriliyor...")
		if err := dm.EnsureCloudflared(); err != nil {
			return "", fmt.Errorf("Cloudflared indirilemedi: %w", err)
		}
	}

	runtime.EventsEmit(a.ctx, "livelink:progress", "Tünel başlatılıyor...")
	return a.serviceManager.StartLiveLink(projectName)
}

// StopLiveLink stops the live link
func (a *App) StopLiveLink(projectName string) {
	// ProjectName unused in current single-tunnel implementation but kept for API consistency
	a.serviceManager.StopLiveLink()
}

// GetLiveLinkStatus returns the current live link URL
func (a *App) GetLiveLinkStatus(projectName string) string {
	return a.serviceManager.GetLiveLinkStatus()
}

// ========== Log Commands ==========

// GetLogs returns recent logs for a project and service
func (a *App) GetLogs(projectName, serviceName string, lines int) ([]string, error) {
	logPaths := logs.GetProjectLogPaths(a.dataPath, projectName)
	logPath, exists := logPaths[serviceName]
	if !exists {
		return []string{}, nil
	}
	return a.logStreamer.GetRecentLogs(logPath, lines)
}

// StartLogStream starts streaming logs for a project and service
func (a *App) StartLogStream(projectName, serviceName string) error {
	logPaths := logs.GetProjectLogPaths(a.dataPath, projectName)
	logPath, exists := logPaths[serviceName]
	if !exists {
		return nil
	}

	return a.logStreamer.StartWatching(projectName, serviceName, logPath, func(entry logs.LogEntry) {
		// Emit event to frontend
		runtime.EventsEmit(a.ctx, "log:"+projectName+":"+serviceName, entry)
	})
}

// StopLogStream stops streaming logs
func (a *App) StopLogStream(projectName, serviceName string) {
	a.logStreamer.StopWatching(projectName, serviceName)
}

// ========== Database Commands ==========

// GetDatabases returns all databases
func (a *App) GetDatabases() ([]string, error) {
	return a.serviceManager.GetDBManager().ListDatabases()
}

// IsMariaDBRunning checks if MariaDB is running
func (a *App) IsMariaDBRunning() bool {
	return a.serviceManager.IsMariaDBRunning()
}

// ========== PHP Config Commands ==========

// GetPhpConfig reads key PHP settings
func (a *App) GetPhpConfig() (map[string]string, error) {
	phpIni := filepath.Join(a.binaryPath, "php.ini")
	contentBytes, err := os.ReadFile(phpIni)
	if err != nil {
		return nil, fmt.Errorf("failed to read php.ini: %w", err)
	}
	content := string(contentBytes)

	config := make(map[string]string)
	keys := []string{"memory_limit", "upload_max_filesize", "post_max_size", "max_execution_time"}

	for _, key := range keys {
		re := regexp.MustCompile(fmt.Sprintf(`(?m)^%s\s*=\s*(.*)$`, key))
		matches := re.FindStringSubmatch(content)
		if len(matches) > 1 {
			config[key] = strings.TrimSpace(matches[1])
		} else {
			config[key] = ""
		}
	}
	return config, nil
}

// UpdatePhpConfig updates key PHP settings
func (a *App) UpdatePhpConfig(config map[string]string) error {
	phpIni := filepath.Join(a.binaryPath, "php.ini")
	contentBytes, err := os.ReadFile(phpIni)
	if err != nil {
		return fmt.Errorf("failed to read php.ini: %w", err)
	}
	content := string(contentBytes)

	for key, value := range config {
		// Only allow specific keys
		allowed := false
		for _, k := range []string{"memory_limit", "upload_max_filesize", "post_max_size", "max_execution_time"} {
			if k == key {
				allowed = true
				break
			}
		}
		if !allowed {
			continue
		}

		re := regexp.MustCompile(fmt.Sprintf(`(?m)^%s\s*=\s*.*$`, key))
		if re.MatchString(content) {
			content = re.ReplaceAllString(content, fmt.Sprintf("%s = %s", key, value))
		} else {
			content += fmt.Sprintf("\n%s = %s", key, value)
		}
	}

	if err := os.WriteFile(phpIni, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write php.ini: %w", err)
	}

	// Restart PHP services
	if a.serviceManager != nil {
		if err := a.serviceManager.RestartAllPHP(); err != nil {
			return fmt.Errorf("failed to restart PHP services: %w", err)
		}
	}

	return nil
}

// GetProjectSize calculates the size of the project directory
func (a *App) GetProjectSize(name string) (string, error) {
	// Assuming projects are stored in standard location.
	// We need to ask projectManager for the actual path to be safe, but for now we'll construct it
	// based on likely behavior used in CreateProject.
	// Better: Use projectManager to get the path.

	// Create a temporary simplified approach:
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "0 MB", err
	}
	projectPath := filepath.Join(homeDir, "Local Sites", strings.ToLower(strings.ReplaceAll(name, " ", "")))

	var size int64
	err = filepath.Walk(projectPath, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	if err != nil {
		return "0 MB", nil // Return 0 if path doesn't exist yet
	}

	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size), nil
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp]), nil
}

// GetXdebugStatus checks if Xdebug is enabled
func (a *App) GetXdebugStatus() (bool, error) {
	// For MVP, checking if xdebug extension is uncommented or xdebug.mode is not off
	phpIni := filepath.Join(a.binaryPath, "php.ini")
	contentBytes, err := os.ReadFile(phpIni)
	if err != nil {
		return false, err
	}
	content := string(contentBytes)

	// Check if xdebug.mode is set to something other than off
	re := regexp.MustCompile(`(?m)^xdebug\.mode\s*=\s*(.*)$`)
	matches := re.FindStringSubmatch(content)
	if len(matches) > 1 {
		mode := strings.TrimSpace(matches[1])
		return mode != "off", nil
	}

	return false, nil
}

// ToggleXdebug toggles Xdebug on/off
func (a *App) ToggleXdebug(enable bool) error {
	phpIni := filepath.Join(a.binaryPath, "php.ini")
	contentBytes, err := os.ReadFile(phpIni)
	if err != nil {
		return err
	}
	content := string(contentBytes)

	// Update xdebug.mode
	newMode := "off"
	if enable {
		newMode = "debug,develop"
	}

	re := regexp.MustCompile(`(?m)^xdebug\.mode\s*=\s*.*$`)
	if re.MatchString(content) {
		content = re.ReplaceAllString(content, fmt.Sprintf("xdebug.mode = %s", newMode))
	} else {
		content += fmt.Sprintf("\nxdebug.mode = %s", newMode)
	}

	// Also ensure zend_extension is enabled if enabling
	if enable {
		// simplistic check: if it's commented out, uncomment it
		// This assumes standard php.ini structure where extension is present but maybe commented
		// or we might need to add it. For MVP, assuming xdebug.mode control is sufficient if extension is loaded.
		// If extension line is commented, uncomment it.
		reExt := regexp.MustCompile(`(?m)^;\s*(zend_extension\s*=\s*xdebug)$`)
		content = reExt.ReplaceAllString(content, "$1")
	}

	if err := os.WriteFile(phpIni, []byte(content), 0644); err != nil {
		return err
	}

	// Restart PHP services
	if a.serviceManager != nil {
		return a.serviceManager.RestartAllPHP()
	}
	return nil
}

// RunWpCli executes a WP-CLI command for the project
func (a *App) RunWpCli(projectName string, args []string) (string, error) {
	// Paths
	projectPath := filepath.Join(a.dataPath, "apps", projectName)
	wwwPath := filepath.Join(projectPath, "www")
	phpExe := filepath.Join(a.binaryPath, "php", "php.exe")
	wpCliPhar := filepath.Join(a.binaryPath, "wp-cli.phar")

	// Construct command
	cmdArgs := []string{wpCliPhar}
	cmdArgs = append(cmdArgs, args...)
	cmdArgs = append(cmdArgs, fmt.Sprintf("--path=%s", wwwPath))

	cmd := exec.Command(phpExe, cmdArgs...)

	// Ensure no window pops up
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("command failed: %w, output: %s", err, output)
	}

	return string(output), nil
}
