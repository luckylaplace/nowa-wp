// Package config provides configuration management for NovaWP projects.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

// ProjectType represents the type of project.
type ProjectType string

const (
	ProjectTypeWordPress ProjectType = "wordpress"
	ProjectTypePHP       ProjectType = "php"
)

// ProjectConfig represents the configuration for a single project.
type ProjectConfig struct {
	Project   ProjectInfo     `toml:"project" json:"project"`
	PHP       PHPConfig       `toml:"php" json:"php"`
	Nginx     NginxConfig     `toml:"nginx" json:"nginx"`
	Database  DBConfig        `toml:"database" json:"database"`
	WordPress WordPressConfig `toml:"wordpress" json:"wordpress"`
}

// ProjectInfo contains basic project information.
type ProjectInfo struct {
	Name      string      `toml:"name" json:"name"`
	Type      ProjectType `toml:"type" json:"type"`
	Domain    string      `toml:"domain" json:"domain"`
	HTTPS     bool        `toml:"https" json:"https"`
	CreatedAt time.Time   `toml:"created_at" json:"createdAt"`
}

// PHPConfig contains PHP-FPM configuration.
type PHPConfig struct {
	Version          string   `toml:"version" json:"version"`
	MemoryLimit      string   `toml:"memory_limit" json:"memoryLimit"`
	MaxExecutionTime int      `toml:"max_execution_time" json:"maxExecutionTime"`
	Extensions       []string `toml:"extensions" json:"extensions"`
	Port             int      `toml:"port" json:"port"`
}

// NginxConfig contains Nginx configuration.
type NginxConfig struct {
	Port int `toml:"port" json:"port"`
}

// DBConfig contains database configuration.
type DBConfig struct {
	Name     string `toml:"name" json:"name"`
	User     string `toml:"user" json:"user"`
	Password string `toml:"password" json:"password"`
}

// WordPressConfig contains WordPress specific configuration.
type WordPressConfig struct {
	AdminUser     string `toml:"admin_user" json:"adminUser"`
	AdminPassword string `toml:"admin_password" json:"adminPassword"`
	AdminEmail    string `toml:"admin_email" json:"adminEmail"`
	SiteTitle     string `toml:"site_title" json:"siteTitle"`
}

// DefaultPHPExtensions are WordPress-required PHP extensions.
var DefaultPHPExtensions = []string{
	"curl",
	"mbstring",
	"mysqli",
	"pdo_mysql",
	"gd",
	"zip",
	"openssl",
	"fileinfo",
	"exif",
	"imagick",
}

// Manager handles project configuration.
type Manager struct {
	dataPath string
}

// NewManager creates a new config manager.
func NewManager(dataPath string) *Manager {
	return &Manager{dataPath: dataPath}
}

// GetProjectPath returns the path to a project's directory.
func (m *Manager) GetProjectPath(projectName string) string {
	return filepath.Join(m.dataPath, "apps", projectName)
}

// GetConfigPath returns the path to a project's config file.
func (m *Manager) GetConfigPath(projectName string) string {
	return filepath.Join(m.GetProjectPath(projectName), ".novawp", "config.toml")
}

// NewDefaultConfig creates a default configuration for a new project.
func NewDefaultConfig(name string, projectType ProjectType, phpVersion string) *ProjectConfig {
	return &ProjectConfig{
		Project: ProjectInfo{
			Name:      name,
			Type:      projectType,
			Domain:    fmt.Sprintf("%s.local", name),
			HTTPS:     true,
			CreatedAt: time.Now(),
		},
		PHP: PHPConfig{
			Version:          phpVersion,
			MemoryLimit:      "256M",
			MaxExecutionTime: 30,
			Extensions:       DefaultPHPExtensions,
			Port:             0, // Will be auto-allocated
		},
		Nginx: NginxConfig{
			Port: 0, // Will be auto-allocated
		},
		Database: DBConfig{
			Name:     fmt.Sprintf("wp_%s", name),
			User:     fmt.Sprintf("user_%s", name),
			Password: "", // Will be generated
		},
	}
}

// Load loads a project configuration from disk.
func (m *Manager) Load(projectName string) (*ProjectConfig, error) {
	configPath := m.GetConfigPath(projectName)

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config ProjectConfig
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// Save saves a project configuration to disk.
func (m *Manager) Save(projectName string, config *ProjectConfig) error {
	configPath := m.GetConfigPath(projectName)

	// Ensure directory exists
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer file.Close()

	encoder := toml.NewEncoder(file)
	if err := encoder.Encode(config); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}

	return nil
}

// Exists checks if a project configuration exists.
func (m *Manager) Exists(projectName string) bool {
	configPath := m.GetConfigPath(projectName)
	_, err := os.Stat(configPath)
	return err == nil
}

// Delete removes a project configuration.
func (m *Manager) Delete(projectName string) error {
	projectPath := m.GetProjectPath(projectName)
	return os.RemoveAll(projectPath)
}

// ListProjects returns a list of all project names.
func (m *Manager) ListProjects() ([]string, error) {
	appsPath := filepath.Join(m.dataPath, "apps")

	entries, err := os.ReadDir(appsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read apps directory: %w", err)
	}

	var projects []string
	for _, entry := range entries {
		if entry.IsDir() {
			configPath := filepath.Join(appsPath, entry.Name(), ".novawp", "config.toml")
			if _, err := os.Stat(configPath); err == nil {
				projects = append(projects, entry.Name())
			}
		}
	}

	return projects, nil
}
