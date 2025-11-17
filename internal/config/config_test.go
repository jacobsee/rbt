package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefault(t *testing.T) {
	cfg, err := Load("/nonexistent/path/.rbt")
	if err != nil {
		t.Fatalf("Expected no error for nonexistent file, got: %v", err)
	}

	if cfg.Git.UpstreamBranch != "upstream-master" {
		t.Errorf("Expected default upstream branch 'upstream-master', got '%s'", cfg.Git.UpstreamBranch)
	}

	if cfg.Git.DownstreamBranch != "downstream-master" {
		t.Errorf("Expected default downstream branch 'downstream-master', got '%s'", cfg.Git.DownstreamBranch)
	}
}

func TestLoadFromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".rbt")

	configContent := `git:
  upstream_branch: "origin/main"
  downstream_branch: "fork/main"
`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Git.UpstreamBranch != "origin/main" {
		t.Errorf("Expected upstream branch 'origin/main', got '%s'", cfg.Git.UpstreamBranch)
	}

	if cfg.Git.DownstreamBranch != "fork/main" {
		t.Errorf("Expected downstream branch 'fork/main', got '%s'", cfg.Git.DownstreamBranch)
	}
}

func TestSaveConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".rbt")

	cfg := &Config{
		Git: GitConfig{
			UpstreamBranch:   "upstream/develop",
			DownstreamBranch: "downstream/develop",
		},
	}

	if err := cfg.Save(configPath); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Failed to load saved config: %v", err)
	}

	if loaded.Git.UpstreamBranch != "upstream/develop" {
		t.Errorf("Expected upstream branch 'upstream/develop', got '%s'", loaded.Git.UpstreamBranch)
	}

	if loaded.Git.DownstreamBranch != "downstream/develop" {
		t.Errorf("Expected downstream branch 'downstream/develop', got '%s'", loaded.Git.DownstreamBranch)
	}
}
