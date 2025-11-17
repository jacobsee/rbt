package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Git GitConfig `yaml:"git"`
}

// GitConfig contains git-specific settings
type GitConfig struct {
	UpstreamBranch   string `yaml:"upstream_branch"`
	DownstreamBranch string `yaml:"downstream_branch"`
}

const defaultConfigFilename = ".rbt"

// findConfigFile searches for the config file starting from the given directory,
// walking upwards through parent directories until found or root is reached.
func findConfigFile(startDir string) string {
	dir := startDir
	for {
		configPath := filepath.Join(dir, defaultConfigFilename)
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Load reads and parses the configuration file
func Load(configPath string) (*Config, error) {
	// If no path specified, search upwards from current directory
	if configPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get current directory: %w", err)
		}
		configPath = findConfigFile(cwd)
		if configPath == "" {
			return GetDefault(), nil
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return GetDefault(), nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// GetDefault returns a default configuration
func GetDefault() *Config {
	return &Config{
		Git: GitConfig{
			UpstreamBranch:   "upstream-master",
			DownstreamBranch: "downstream-master",
		},
	}
}

// Save writes the configuration to a file
func (c *Config) Save(configPath string) error {
	if configPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get current directory: %w", err)
		}
		configPath = filepath.Join(cwd, defaultConfigFilename)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
