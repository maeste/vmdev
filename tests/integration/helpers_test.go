package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/internal/vm"
	"github.com/user/vmdev/pkg/types"
)

// TestHelper provides helper functions for integration tests
type TestHelper struct {
	TempDir string
	Config  *types.GlobalConfig
}

// NewTestHelper creates a new test helper with temporary directories
func NewTestHelper(t *testing.T) *TestHelper {
	tmpDir := t.TempDir()

	cfg := &types.GlobalConfig{
		Version: "1.0",
		Paths: types.PathsConfig{
			Projects:  filepath.Join(tmpDir, "projects"),
			Templates: filepath.Join(tmpDir, "templates"),
			VMs:       filepath.Join(tmpDir, "vms"),
			Secrets:   filepath.Join(tmpDir, "secrets"),
		},
		Defaults: types.DefaultsConfig{
			BaseTemplate: "nixos",
			VCPUs:        4,
			Memory:       4096,
		},
	}

	// Create directories
	for _, path := range []string{cfg.Paths.Projects, cfg.Paths.Templates, cfg.Paths.VMs, cfg.Paths.Secrets} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatalf("Failed to create directory %s: %v", path, err)
		}
	}

	return &TestHelper{
		TempDir: tmpDir,
		Config:  cfg,
	}
}

// Cleanup removes the temporary directory
func (h *TestHelper) Cleanup(t *testing.T) {
	if err := os.RemoveAll(h.TempDir); err != nil {
		t.Logf("Warning: failed to cleanup temp dir: %v", err)
	}
}

// SetupMockNixBinaries creates mock nix binaries for testing
func SetupMockNixBinaries(t *testing.T, binDir string) {
	// Create mock nix binary
	nixContent := `#!/bin/bash
# Mock nix binary for testing
case "$1" in
	--version)
		echo "nix (Nix) 2.20.1"
		;;
	run)
		# Simulate VM startup - just exit successfully
		exit 0
		;;
	build)
		# Simulate VM build
		exit 0
		;;
	*)
		exit 0
		;;
esac
`
	nixPath := filepath.Join(binDir, "nix")
	if err := os.WriteFile(nixPath, []byte(nixContent), 0755); err != nil {
		t.Fatalf("Failed to create mock nix: %v", err)
	}

	// Create mock pgrep binary
	pgrepContent := `#!/bin/bash
# Mock pgrep for testing - always return "not found" (VM not running)
exit 1
`
	pgrepPath := filepath.Join(binDir, "pgrep")
	if err := os.WriteFile(pgrepPath, []byte(pgrepContent), 0755); err != nil {
		t.Fatalf("Failed to create mock pgrep: %v", err)
	}

	// Create mock pkill binary
	pkillContent := `#!/bin/bash
# Mock pkill for testing
exit 0
`
	pkillPath := filepath.Join(binDir, "pkill")
	if err := os.WriteFile(pkillPath, []byte(pkillContent), 0755); err != nil {
		t.Fatalf("Failed to create mock pkill: %v", err)
	}
}

// SetupMockNixBinariesWithRunningVM creates mocks where VM appears to be running
func SetupMockNixBinariesWithRunningVM(t *testing.T, binDir string, vmName string) {
	// Create mock nix binary
	nixContent := `#!/bin/bash
# Mock nix binary for testing
case "$1" in
	--version)
		echo "nix (Nix) 2.20.1"
		;;
	run)
		# Simulate VM startup - stay running
		sleep 3600
		;;
	build)
		# Simulate VM build
		exit 0
		;;
	*)
		exit 0
		;;
esac
`
	nixPath := filepath.Join(binDir, "nix")
	if err := os.WriteFile(nixPath, []byte(nixContent), 0755); err != nil {
		t.Fatalf("Failed to create mock nix: %v", err)
	}

	// Create mock pgrep that finds the VM
	pgrepContent := `#!/bin/bash
# Mock pgrep that simulates finding a running VM
echo "12345 qemu-system-x86_64.*` + vmName + `"
exit 0
`
	pgrepPath := filepath.Join(binDir, "pgrep")
	if err := os.WriteFile(pgrepPath, []byte(pgrepContent), 0755); err != nil {
		t.Fatalf("Failed to create mock pgrep: %v", err)
	}

	// Create mock pkill binary
	pkillContent := `#!/bin/bash
# Mock pkill for testing
exit 0
`
	pkillPath := filepath.Join(binDir, "pkill")
	if err := os.WriteFile(pkillPath, []byte(pkillContent), 0755); err != nil {
		t.Fatalf("Failed to create mock pkill: %v", err)
	}
}

// SetupTemplateDir creates a basic template directory structure
func SetupTemplateDir(t *testing.T, templatesDir string) {
	// Create base template
	baseDir := filepath.Join(templatesDir, "base", "nixos")
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		t.Fatalf("Failed to create base template dir: %v", err)
	}

	templateYaml := `description: Basic NixOS base template
requirements: []
variables: []
`
	if err := os.WriteFile(filepath.Join(baseDir, "template.yaml"), []byte(templateYaml), 0644); err != nil {
		t.Fatalf("Failed to write template.yaml: %v", err)
	}

	// Create runtime templates
	runtimeDir := filepath.Join(templatesDir, "runtimes", "python311")
	if err := os.MkdirAll(runtimeDir, 0755); err != nil {
		t.Fatalf("Failed to create runtime template dir: %v", err)
	}

	runtimeYaml := `description: Python 3.11 runtime
requirements:
  - nixpkgs
variables: []
`
	if err := os.WriteFile(filepath.Join(runtimeDir, "template.yaml"), []byte(runtimeYaml), 0644); err != nil {
		t.Fatalf("Failed to write runtime template.yaml: %v", err)
	}

	// Create another runtime
	nodeDir := filepath.Join(templatesDir, "runtimes", "nodejs20")
	if err := os.MkdirAll(nodeDir, 0755); err != nil {
		t.Fatalf("Failed to create nodejs template dir: %v", err)
	}

	nodeYaml := `description: Node.js 20 runtime
requirements:
  - nixpkgs
variables: []
`
	if err := os.WriteFile(filepath.Join(nodeDir, "template.yaml"), []byte(nodeYaml), 0644); err != nil {
		t.Fatalf("Failed to write nodejs template.yaml: %v", err)
	}

	// Create AI provider template
	aiDir := filepath.Join(templatesDir, "ai-providers", "claude-sonnet")
	if err := os.MkdirAll(aiDir, 0755); err != nil {
		t.Fatalf("Failed to create AI provider template dir: %v", err)
	}

	aiYaml := `description: Claude Sonnet AI provider
requirements:
  - api keys
variables: []
`
	if err := os.WriteFile(filepath.Join(aiDir, "template.yaml"), []byte(aiYaml), 0644); err != nil {
		t.Fatalf("Failed to write AI template.yaml: %v", err)
	}
}

// GetVMConfig returns a standard VM configuration for testing
func GetVMConfig(name string) *types.VMConfig {
	return &types.VMConfig{
		Name:       name,
		Base:       "nixos",
		Runtimes:   []string{"python311"},
		AIProvider: "claude-sonnet",
		VCPUs:      4,
		Memory:     4096,
		SSHPort:    2222,
	}
}

// RunCommandWithEnv runs a command with modified environment
func RunCommandWithEnv(cmd *exec.Cmd, env map[string]string) {
	for k, v := range env {
		cmd.Env = append(os.Environ(), k+"="+v)
	}
}

// VerifyFileExists verifies that a file exists
func VerifyFileExists(t *testing.T, path string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("Expected file %s to exist", path)
	}
}

// VerifyFileNotExists verifies that a file does not exist
func VerifyFileNotExists(t *testing.T, path string) {
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("Expected file %s to not exist", path)
	}
}

// VerifyFileContains verifies that a file contains the expected string
func VerifyFileContains(t *testing.T, path string, expected string) {
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", path, err)
	}
	content := string(data)
	if len(content) < len(expected) || (len(content) > len(expected) && !contains(content, expected)) {
		t.Errorf("Expected file %s to contain %q, got %q", path, expected, content)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// SkipIfShort skips the test if -short flag is set (for quick CI runs)
func SkipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
}

// InitConfig initializes a test configuration
func InitConfig(t *testing.T, cfg *types.GlobalConfig) *config.Config {
	// This is a placeholder - the actual config loading is done via Viper
	// In tests, we use the config directly
	return nil
}
