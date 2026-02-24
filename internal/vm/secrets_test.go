package vm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/internal/secrets"
	"github.com/user/vmdev/pkg/types"
)

// Test helper to create a temporary secrets directory with secrets
func createTestSecretsForInjection(t *testing.T) (string, func()) {
	tmpDir, err := os.MkdirTemp("", "vmdev-secrets-inject-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	// Create secret files
	os.WriteFile(filepath.Join(tmpDir, secrets.SecretAnthropic), []byte("sk-ant-test-key"), 0600)
	os.WriteFile(filepath.Join(tmpDir, secrets.SecretOpenAI), []byte("sk-openai-test-key"), 0600)

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
}

func TestGenerateConfigWithSecrets(t *testing.T) {
	tmpDir, cleanup := createTestSecretsForInjection(t)
	defer cleanup()

	// Create VM config
	vmCfg := &types.VMConfig{
		Name:      "test-vm",
		Base:      "nixos",
		VCPUs:     4,
		Memory:    4096,
		SSHPort:   22,
		Runtimes:  []string{"python311"},
		AIProvider: "claude-sonnet",
	}

	// Create global config with secrets path
	globalCfg := &types.GlobalConfig{
		Version: "1.0",
		Paths: types.PathsConfig{
			Projects: "/tmp/projects",
			Templates: "/tmp/templates",
			VMs: "/tmp/vms",
			Secrets: tmpDir,
		},
		Defaults: types.DefaultsConfig{
			BaseTemplate: "nixos",
			VCPUs: 4,
			Memory: 4096,
		},
	}

	// Create VM with secrets
	v := New(vmCfg, globalCfg)

	// Create VM directory
	if err := os.MkdirAll(v.Dir, 0755); err != nil {
		t.Fatalf("failed to create VM dir: %v", err)
	}

	// Load secrets
	if err := v.LoadSecrets(globalCfg); err != nil {
		t.Fatalf("failed to load secrets: %v", err)
	}

	// Generate config
	if err := v.GenerateConfig(); err != nil {
		t.Fatalf("failed to generate config: %v", err)
	}

	// Read generated config
	configPath := filepath.Join(v.Dir, "configuration.nix")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read generated config: %v", err)
	}

	configContent := string(data)

	// Verify environment variables section is present
	if !contains(configContent, "environment.sessionVariables") {
		t.Error("expected environment.sessionVariables in config")
	}

	// Verify ANTHROPIC_API_KEY is set (with placeholder, not actual value)
	if !contains(configContent, "ANTHROPIC_API_KEY") {
		t.Error("expected ANTHROPIC_API_KEY in config")
	}

	// Verify OPENAI_API_KEY is set
	if !contains(configContent, "OPENAI_API_KEY") {
		t.Error("expected OPENAI_API_KEY in config")
	}

	// Verify the actual secret values are NOT in the config file (security)
	if contains(configContent, "sk-ant-test-key") {
		t.Error("secret value should NOT be in generated config")
	}
	if contains(configContent, "sk-openai-test-key") {
		t.Error("secret value should NOT be in generated config")
	}
}

func TestGenerateConfigWithoutSecrets(t *testing.T) {
	// Create VM config without secrets
	vmCfg := &types.VMConfig{
		Name:      "test-vm",
		Base:      "nixos",
		VCPUs:     4,
		Memory:    4096,
		SSHPort:   22,
		Runtimes:  []string{"python311"},
		AIProvider: "claude-sonnet",
	}

	// Create global config without secrets path
	globalCfg := &types.GlobalConfig{
		Version: "1.0",
		Paths: types.PathsConfig{
			Projects: "/tmp/projects",
			Templates: "/tmp/templates",
			VMs: "/tmp/vms",
			Secrets: "", // No secrets directory
		},
		Defaults: types.DefaultsConfig{
			BaseTemplate: "nixos",
			VCPUs: 4,
			Memory: 4096,
		},
	}

	// Create VM
	tmpVMDir, err := os.MkdirTemp("", "vmdev-no-secrets-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpVMDir)

	v := New(vmCfg, globalCfg)
	v.Dir = tmpVMDir

	// Generate config
	if err := v.GenerateConfig(); err != nil {
		t.Fatalf("failed to generate config: %v", err)
	}

	// Read generated config
	configPath := filepath.Join(v.Dir, "configuration.nix")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read generated config: %v", err)
	}

	configContent := string(data)

	// Verify environment variables section is NOT present when no secrets
	if contains(configContent, "environment.sessionVariables") {
		t.Error("should NOT have environment.sessionVariables when no secrets")
	}
}

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && len(s) >= len(substr) &&
		   (s == substr || containsAt(s, substr) > -1)
}

func containsAt(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
