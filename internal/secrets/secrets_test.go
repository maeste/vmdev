package secrets

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/pkg/types"
)

// Test helper to create a temporary secrets directory
func createTestSecretsDir(t *testing.T) (string, func()) {
	tmpDir, err := os.MkdirTemp("", "vmdev-secrets-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
}

// Test helper to create a GlobalConfig with test paths
func createTestConfig(t *testing.T, secretsDir string) *types.GlobalConfig {
	return &types.GlobalConfig{
		Version: "1.0",
		Paths: types.PathsConfig{
			Projects:  "/tmp/projects",
			Templates: "/tmp/templates",
			VMs:       "/tmp/vms",
			Secrets:   secretsDir,
		},
		Defaults: types.DefaultsConfig{
			BaseTemplate: "nixos",
			VCPUs:        4,
			Memory:       4096,
		},
	}
}

func TestLoadSecretsFromEmptyDirectory(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s == nil {
		t.Fatal("expected non-nil Secrets")
	}

	if s.GetAnthropic() != "" {
		t.Error("expected empty anthropic key")
	}

	if s.GetOpenAI() != "" {
		t.Error("expected empty openai key")
	}
}

func TestLoadAnthropicKey(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret file
	secretPath := filepath.Join(tmpDir, SecretAnthropic)
	err := os.WriteFile(secretPath, []byte("sk-ant-test-key-12345"), 0600)
	if err != nil {
		t.Fatalf("failed to write secret: %v", err)
	}

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.GetAnthropic() != "sk-ant-test-key-12345" {
		t.Errorf("expected secret value, got: %s", s.GetAnthropic())
	}
}

func TestLoadOpenAIKey(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret file
	secretPath := filepath.Join(tmpDir, SecretOpenAI)
	err := os.WriteFile(secretPath, []byte("sk-test-openai-key"), 0600)
	if err != nil {
		t.Fatalf("failed to write secret: %v", err)
	}

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.GetOpenAI() != "sk-test-openai-key" {
		t.Errorf("expected secret value, got: %s", s.GetOpenAI())
	}
}

func TestLoadGitHubToken(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret file
	secretPath := filepath.Join(tmpDir, SecretGitHub)
	err := os.WriteFile(secretPath, []byte("ghp_test_token_12345"), 0600)
	if err != nil {
		t.Fatalf("failed to write secret: %v", err)
	}

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.GetGitHub() != "ghp_test_token_12345" {
		t.Errorf("expected secret value, got: %s", s.GetGitHub())
	}
}

func TestLoadMultipleSecrets(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create multiple secret files
	os.WriteFile(filepath.Join(tmpDir, SecretAnthropic), []byte("sk-ant-key"), 0600)
	os.WriteFile(filepath.Join(tmpDir, SecretOpenAI), []byte("sk-openai-key"), 0600)
	os.WriteFile(filepath.Join(tmpDir, SecretGitHub), []byte("ghp-token"), 0600)

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.GetAnthropic() != "sk-ant-key" {
		t.Errorf("expected anthropic key")
	}
	if s.GetOpenAI() != "sk-openai-key" {
		t.Errorf("expected openai key")
	}
	if s.GetGitHub() != "ghp-token" {
		t.Errorf("expected github token")
	}
}

func TestLoadPerVMSecrets(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create global secret
	globalPath := filepath.Join(tmpDir, SecretAnthropic)
	os.WriteFile(globalPath, []byte("global-key"), 0600)

	// Create VM-specific secret
	vmDir := filepath.Join(tmpDir, "myvm")
	os.MkdirAll(vmDir, 0700)
	vmPath := filepath.Join(vmDir, SecretOpenAI)
	os.WriteFile(vmPath, []byte("vm-specific-key"), 0600)

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "myvm")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Global secret should be loaded
	if s.GetAnthropic() != "global-key" {
		t.Errorf("expected global anthropic key")
	}

	// VM-specific secret should be loaded
	if s.GetOpenAI() != "vm-specific-key" {
		t.Errorf("expected vm-specific openai key")
	}
}

func TestVMSecretsOverrideGlobal(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create global secret
	globalPath := filepath.Join(tmpDir, SecretAnthropic)
	os.WriteFile(globalPath, []byte("global-key"), 0600)

	// Create VM-specific secret with same name
	vmDir := filepath.Join(tmpDir, "myvm")
	os.MkdirAll(vmDir, 0700)
	vmPath := filepath.Join(vmDir, SecretAnthropic)
	os.WriteFile(vmPath, []byte("override-key"), 0600)

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "myvm")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// VM-specific secret should override global
	if s.GetAnthropic() != "override-key" {
		t.Errorf("expected override key, got: %s", s.GetAnthropic())
	}
}

func TestGetEnvironmentVars(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret files
	os.WriteFile(filepath.Join(tmpDir, SecretAnthropic), []byte("sk-ant-key"), 0600)
	os.WriteFile(filepath.Join(tmpDir, SecretOpenAI), []byte("sk-openai-key"), 0600)
	os.WriteFile(filepath.Join(tmpDir, SecretGitHub), []byte("ghp-token"), 0600)

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envVars := s.GetEnvironmentVars()

	if envVars["ANTHROPIC_API_KEY"] != "sk-ant-key" {
		t.Errorf("expected ANTHROPIC_API_KEY")
	}
	if envVars["OPENAI_API_KEY"] != "sk-openai-key" {
		t.Errorf("expected OPENAI_API_KEY")
	}
	if envVars["GITHUB_TOKEN"] != "ghp-token" {
		t.Errorf("expected GITHUB_TOKEN")
	}
}

func TestGetEnvironmentVarsEmptySecrets(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envVars := s.GetEnvironmentVars()

	if len(envVars) != 0 {
		t.Errorf("expected empty env vars, got: %d", len(envVars))
	}
}

func TestGetNonExistentSecret(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Get should return empty string for non-existent secret
	if s.Get("nonexistent") != "" {
		t.Error("expected empty string for non-existent secret")
	}

	// Has should return false
	if s.Has("nonexistent") {
		t.Error("expected false for non-existent secret")
	}
}

func TestSecretValueTrimming(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret with whitespace
	secretPath := filepath.Join(tmpDir, SecretAnthropic)
	os.WriteFile(secretPath, []byte("  sk-ant-key-with-spaces  \n"), 0600)

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Value should be trimmed
	if s.GetAnthropic() != "sk-ant-key-with-spaces" {
		t.Errorf("expected trimmed value, got: %s", s.GetAnthropic())
	}
}

func TestEnsureSecretsDir(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	secretsPath := filepath.Join(tmpDir, "secrets")
	cfg := createTestConfig(t, secretsPath)

	err := EnsureSecretsDir(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check directory was created
	info, err := os.Stat(secretsPath)
	if err != nil {
		t.Fatalf("failed to stat secrets dir: %v", err)
	}

	// Check permissions (0700)
	if info.Mode().Perm()&0077 != 0 {
		t.Errorf("expected restrictive permissions, got: %o", info.Mode().Perm())
	}
}

func TestWriteSecret(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	cfg := createTestConfig(t, tmpDir)

	err := WriteSecret(cfg, SecretAnthropic, "test-secret-value", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check file was created
	secretPath := filepath.Join(tmpDir, SecretAnthropic)
	info, err := os.Stat(secretPath)
	if err != nil {
		t.Fatalf("failed to stat secret file: %v", err)
	}

	// Check permissions (0600)
	if info.Mode().Perm()&0077 != 0 {
		t.Errorf("expected restrictive permissions, got: %o", info.Mode().Perm())
	}

	// Check value
	data, err := os.ReadFile(secretPath)
	if err != nil {
		t.Fatalf("failed to read secret: %v", err)
	}
	if string(data) != "test-secret-value" {
		t.Errorf("expected secret value, got: %s", string(data))
	}
}

func TestWriteSecretToVMDir(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	cfg := createTestConfig(t, tmpDir)

	err := WriteSecret(cfg, SecretOpenAI, "vm-secret", "myvm")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check file was created in VM directory
	secretPath := filepath.Join(tmpDir, "myvm", SecretOpenAI)
	info, err := os.Stat(secretPath)
	if err != nil {
		t.Fatalf("failed to stat secret file: %v", err)
	}

	// Check permissions (0600)
	if info.Mode().Perm()&0077 != 0 {
		t.Errorf("expected restrictive permissions, got: %o", info.Mode().Perm())
	}
}

func TestWriteInvalidSecretName(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	cfg := createTestConfig(t, tmpDir)

	err := WriteSecret(cfg, "invalid.name", "value", "")
	if err == nil {
		t.Error("expected error for invalid secret name")
	}
}

func TestDeleteSecret(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret file
	secretPath := filepath.Join(tmpDir, SecretAnthropic)
	os.WriteFile(secretPath, []byte("test-value"), 0600)

	cfg := createTestConfig(t, tmpDir)

	err := DeleteSecret(cfg, SecretAnthropic, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check file was deleted
	if _, err := os.Stat(secretPath); !os.IsNotExist(err) {
		t.Error("expected secret to be deleted")
	}
}

func TestDeleteNonExistentSecret(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	cfg := createTestConfig(t, tmpDir)

	err := DeleteSecret(cfg, SecretAnthropic, "")
	if err == nil {
		t.Error("expected error for non-existent secret")
	}
}

func TestLoadFromNonExistentDirectory(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	nonExistentPath := filepath.Join(tmpDir, "nonexistent")
	cfg := createTestConfig(t, nonExistentPath)

	// Should not return an error, just empty secrets
	s, err := Load(cfg, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s == nil {
		t.Fatal("expected non-nil Secrets")
	}

	if s.GetAnthropic() != "" {
		t.Error("expected empty secrets")
	}
}

func TestValidateSecretPermissions(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret with wrong permissions
	secretPath := filepath.Join(tmpDir, SecretAnthropic)
	os.WriteFile(secretPath, []byte("test"), 0644) // Wrong: group/other can read

	cfg := createTestConfig(t, tmpDir)

	warnings, err := ValidateSecretPermissions(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(warnings) == 0 {
		t.Error("expected warning for wrong permissions")
	}
}

func TestValidateSecretPermissionsCorrect(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret with correct permissions
	secretPath := filepath.Join(tmpDir, SecretAnthropic)
	os.WriteFile(secretPath, []byte("test"), 0600)

	cfg := createTestConfig(t, tmpDir)

	warnings, err := ValidateSecretPermissions(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestListSecretFiles(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret files
	os.WriteFile(filepath.Join(tmpDir, SecretAnthropic), []byte("test1"), 0600)
	os.WriteFile(filepath.Join(tmpDir, SecretOpenAI), []byte("test2"), 0600)

	// Create VM-specific secret
	vmDir := filepath.Join(tmpDir, "myvm")
	os.MkdirAll(vmDir, 0700)
	os.WriteFile(filepath.Join(vmDir, SecretGitHub), []byte("test3"), 0600)

	cfg := createTestConfig(t, tmpDir)

	infos, err := ListSecretFiles(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should find 3 secrets
	if len(infos) != 3 {
		t.Errorf("expected 3 secrets, got: %d", len(infos))
	}

	// Check for expected secret names
	found := make(map[string]bool)
	for _, info := range infos {
		found[info.Name] = true
	}

	if !found[SecretAnthropic] {
		t.Error("expected anthropic.key in list")
	}
	if !found[SecretOpenAI] {
		t.Error("expected openai.key in list")
	}
	if !found[filepath.Join("myvm", SecretGitHub)] {
		t.Error("expected myvm/github.token in list")
	}
}

func TestGetAll(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create secret files
	os.WriteFile(filepath.Join(tmpDir, SecretAnthropic), []byte("ant-key"), 0600)
	os.WriteFile(filepath.Join(tmpDir, SecretOpenAI), []byte("openai-key"), 0600)

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	all := s.GetAll()

	if len(all) != 2 {
		t.Errorf("expected 2 secrets, got: %d", len(all))
	}

	if all[SecretAnthropic] != "ant-key" {
		t.Error("expected anthropic key in GetAll")
	}

	// Verify it's a copy - modifying the returned map shouldn't affect the original
	all[SecretAnthropic] = "modified"
	if s.GetAnthropic() != "ant-key" {
		t.Error("GetAll should return a copy")
	}
}

func TestIgnoreInvalidFiles(t *testing.T) {
	tmpDir, cleanup := createTestSecretsDir(t)
	defer cleanup()

	// Create invalid secret files (not in our allowlist)
	os.WriteFile(filepath.Join(tmpDir, "random.txt"), []byte("should be ignored"), 0600)
	os.WriteFile(filepath.Join(tmpDir, "config"), []byte("should be ignored"), 0600)

	// Create valid secret
	os.WriteFile(filepath.Join(tmpDir, SecretAnthropic), []byte("valid-key"), 0600)

	cfg := createTestConfig(t, tmpDir)
	s, err := Load(cfg, "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should only have the valid secret
	if s.GetAnthropic() != "valid-key" {
		t.Error("expected valid key")
	}

	// Should not have the invalid files
	if s.Get("random.txt") != "" {
		t.Error("random.txt should be ignored")
	}
	if s.Get("config") != "" {
		t.Error("config should be ignored")
	}
}
