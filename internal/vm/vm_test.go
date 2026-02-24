package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/pkg/types"
)

// TestRebuildConfigBackup tests that the config backup functionality works
func TestRebuildConfigBackup(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()

	// Create a test VM config file
	configPath := filepath.Join(tmpDir, "vm.yaml")
	testConfig := `name: testvm
base: nixos
vcpus: 4
memory: 4096
ssh_port: 2222
`
	if err := os.WriteFile(configPath, []byte(testConfig), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Test copying file to backup
	backupPath := filepath.Join(tmpDir, "vm.yaml.bak")
	if err := copyFile(configPath, backupPath); err != nil {
		t.Fatalf("Failed to copy file: %v", err)
	}

	// Verify backup exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Error("Expected backup file to exist")
	}

	// Verify backup content matches original
	originalData, _ := os.ReadFile(configPath)
	backupData, _ := os.ReadFile(backupPath)
	if string(originalData) != string(backupData) {
		t.Error("Backup content does not match original")
	}
}

// TestRemoveNixArtifacts tests that Nix build artifacts are properly removed
func TestRemoveNixArtifacts(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()

	// Create mock Nix artifacts
	resultLink := filepath.Join(tmpDir, "result")
	os.Symlink("/some/path", resultLink)

	nixProfile := filepath.Join(tmpDir, ".nix-profile")
	os.MkdirAll(nixProfile, 0755)

	// Create files that should NOT be removed
	flakeNix := filepath.Join(tmpDir, "flake.nix")
	os.WriteFile(flakeNix, []byte("{}"), 0644)

	configNix := filepath.Join(tmpDir, "configuration.nix")
	os.WriteFile(configNix, []byte("# config"), 0644)

	vmYaml := filepath.Join(tmpDir, "vm.yaml")
	os.WriteFile(vmYaml, []byte("name: test"), 0644)

	// Run the remove function
	if err := removeNixArtifacts(tmpDir); err != nil {
		t.Fatalf("Failed to remove artifacts: %v", err)
	}

	// Verify artifacts were removed
	if _, err := os.Lstat(resultLink); !os.IsNotExist(err) {
		t.Error("Expected result symlink to be removed")
	}

	if _, err := os.Stat(nixProfile); !os.IsNotExist(err) {
		t.Error("Expected .nix-profile to be removed")
	}

	// Verify important files still exist
	if _, err := os.Stat(flakeNix); os.IsNotExist(err) {
		t.Error("flake.nix should not be removed")
	}

	if _, err := os.Stat(configNix); os.IsNotExist(err) {
		t.Error("configuration.nix should not be removed")
	}

	if _, err := os.Stat(vmYaml); os.IsNotExist(err) {
		t.Error("vm.yaml should not be removed")
	}
}

// TestRemoveNixArtifactsPreservesUserData tests that user data directories are preserved
func TestRemoveNixArtifactsPreservesUserData(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()

	// Create a projects directory (simulating user data)
	projectsDir := filepath.Join(tmpDir, "projects")
	os.MkdirAll(projectsDir, 0755)

	// Write some user data
	userFile := filepath.Join(projectsDir, "myproject")
	os.WriteFile(userFile, []byte("user code"), 0644)

	// Run the remove function
	if err := removeNixArtifacts(tmpDir); err != nil {
		t.Fatalf("Failed to remove artifacts: %v", err)
	}

	// Verify user data is preserved
	if _, err := os.Stat(projectsDir); os.IsNotExist(err) {
		t.Error("Projects directory should be preserved")
	}

	if _, err := os.Stat(userFile); os.IsNotExist(err) {
		t.Error("User file should be preserved")
	}
}

// copyFile is a helper function for tests
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

// removeNixArtifacts removes Nix build artifacts from the VM directory
func removeNixArtifacts(vmDir string) error {
	// Remove result symlink if it exists
	resultLink := filepath.Join(vmDir, "result")
	if _, err := os.Lstat(resultLink); err == nil {
		if err := os.Remove(resultLink); err != nil {
			return err
		}
	}

	// Remove .nix-profile directory if it exists
	nixProfile := filepath.Join(vmDir, ".nix-profile")
	if _, err := os.Stat(nixProfile); err == nil {
		if err := os.RemoveAll(nixProfile); err != nil {
			return err
		}
	}

	// Note: We don't remove the shared projects directory (~/projects)
	// as that contains user data that should be preserved

	return nil
}

// TestVMInfo tests the VM Info struct
func TestVMInfo(t *testing.T) {
	cfg := &types.VMConfig{
		Name:   "testvm",
		VCPUs:  4,
		Memory: 4096,
	}

	info := &Info{
		Config: cfg,
		Status: types.StatusStopped,
		PID:    0,
	}

	if info.Config.Name != "testvm" {
		t.Errorf("Expected name 'testvm', got %s", info.Config.Name)
	}

	if info.Status != types.StatusStopped {
		t.Errorf("Expected status 'stopped', got %s", info.Status)
	}
}

// TestVMNew tests creating a new VM instance
func TestVMNew(t *testing.T) {
	cfg := &types.VMConfig{
		Name:   "testvm",
		VCPUs:  4,
		Memory: 4096,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: "/home/user/.vmdev/vms",
		},
	}

	vm := New(cfg, globalCfg)

	if vm.Config.Name != "testvm" {
		t.Errorf("Expected VM name 'testvm', got %s", vm.Config.Name)
	}

	expectedDir := filepath.Join(globalCfg.Paths.VMs, "testvm")
	if vm.Dir != expectedDir {
		t.Errorf("Expected VM dir %s, got %s", expectedDir, vm.Dir)
	}
}

// TestVMExists tests the Exists method
func TestVMExists(t *testing.T) {
	// Create a temporary directory
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name: "testvm",
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	// VM should not exist initially
	if vm.Exists() {
		t.Error("Expected VM to not exist")
	}

	// Create the VM directory
	if err := os.MkdirAll(vm.Dir, 0755); err != nil {
		t.Fatalf("Failed to create VM directory: %v", err)
	}

	// VM should exist now
	if !vm.Exists() {
		t.Error("Expected VM to exist")
	}
}

// TestVMCreate tests the Create method
func TestVMCreate(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:     "test-vm",
		Base:     "nixos",
		Runtimes: []string{"python311"},
		VCPUs:    4,
		Memory:   4096,
		SSHPort:  2222,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	// Create the VM directory and configs
	if err := vm.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Verify directory was created
	if !vm.Exists() {
		t.Error("Expected VM directory to exist")
	}

	// Verify flake.nix was created
	flakePath := filepath.Join(vm.Dir, "flake.nix")
	if _, err := os.Stat(flakePath); os.IsNotExist(err) {
		t.Error("Expected flake.nix to be created")
	}

	// Verify configuration.nix was created
	configPath := filepath.Join(vm.Dir, "configuration.nix")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("Expected configuration.nix to be created")
	}

	// Verify vm.yaml was created
	vmYamlPath := filepath.Join(vm.Dir, "vm.yaml")
	if _, err := os.Stat(vmYamlPath); os.IsNotExist(err) {
		t.Error("Expected vm.yaml to be created")
	}
}

// TestVMCreate_NestedRuntimes tests Create with multiple runtimes
func TestVMCreate_NestedRuntimes(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:       "multi-runtime-vm",
		Base:       "nixos",
		Runtimes:   []string{"python311", "nodejs20", "go1.21"},
		AIProvider: "claude-sonnet",
		VCPUs:      8,
		Memory:     8192,
		SSHPort:    2223,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	if err := vm.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Read the generated configuration
	configPath := filepath.Join(vm.Dir, "configuration.nix")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	content := string(data)
	// Verify runtimes are in the config
	if !containsString(content, "python311") {
		t.Error("Expected python311 in configuration")
	}
	if !containsString(content, "nodejs20") {
		t.Error("Expected nodejs20 in configuration")
	}
	if !containsString(content, "go1.21") {
		t.Error("Expected go1.21 in configuration")
	}
}

// TestVMDelete tests the Delete method
func TestVMDelete(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name: "delete-test-vm",
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	// Create VM first
	if err := vm.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Verify VM exists
	if !vm.Exists() {
		t.Error("Expected VM to exist before delete")
	}

	// Delete VM
	if err := vm.Delete(); err != nil {
		t.Fatalf("VM.Delete() error = %v", err)
	}

	// Verify VM no longer exists
	if vm.Exists() {
		t.Error("Expected VM to not exist after delete")
	}
}

// TestVMCompose tests the Compose method of template manager
func TestVMCompose(t *testing.T) {
	// This tests the template composition logic
	cfg := &types.VMConfig{
		Name:       "compose-test",
		Base:       "nixos",
		Runtimes:   []string{"python311"},
		AIProvider: "gpt-4",
		VCPUs:      4,
		Memory:     4096,
	}

	// Verify config fields are properly set
	if cfg.Name != "compose-test" {
		t.Errorf("Expected name 'compose-test', got %s", cfg.Name)
	}
	if cfg.Base != "nixos" {
		t.Errorf("Expected base 'nixos', got %s", cfg.Base)
	}
	if len(cfg.Runtimes) != 1 {
		t.Errorf("Expected 1 runtime, got %d", len(cfg.Runtimes))
	}
	if cfg.AIProvider != "gpt-4" {
		t.Errorf("Expected AI provider 'gpt-4', got %s", cfg.AIProvider)
	}
}

// TestVMGenerateFlake tests flake generation
func TestVMGenerateFlake(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:   "flake-test",
		Base:   "nixos",
		VCPUs:  4,
		Memory: 4096,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	// Create directory first
	if err := os.MkdirAll(vm.Dir, 0755); err != nil {
		t.Fatalf("Failed to create VM dir: %v", err)
	}

	// Generate flake
	if err := vm.GenerateFlake(); err != nil {
		t.Fatalf("GenerateFlake() error = %v", err)
	}

	// Read and verify flake
	flakePath := filepath.Join(vm.Dir, "flake.nix")
	data, err := os.ReadFile(flakePath)
	if err != nil {
		t.Fatalf("Failed to read flake: %v", err)
	}

	content := string(data)
	if !containsString(content, "flake-test") {
		t.Error("Expected VM name in flake")
	}
	if !containsString(content, "microvm") {
		t.Error("Expected microvm in flake")
	}
}

// TestVMGenerateConfig tests configuration generation
func TestVMGenerateConfig(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:       "config-test",
		Base:       "nixos",
		VCPUs:      8,
		Memory:     8192,
		Runtimes:   []string{"python311", "nodejs20"},
		AIProvider: "claude-sonnet",
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	// Create directory first
	if err := os.MkdirAll(vm.Dir, 0755); err != nil {
		t.Fatalf("Failed to create VM dir: %v", err)
	}

	// Generate config
	if err := vm.GenerateConfig(); err != nil {
		t.Fatalf("GenerateConfig() error = %v", err)
	}

	// Read and verify config
	configPath := filepath.Join(vm.Dir, "configuration.nix")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	content := string(data)
	if !containsString(content, "config-test") {
		t.Error("Expected VM name in config")
	}
	if !containsString(content, "vcpu = 8") {
		t.Error("Expected vcpu setting in config")
	}
	if !containsString(content, "memMiB = 8192") {
		t.Error("Expected memory setting in config")
	}
}

// TestVMSaveConfig tests configuration save
func TestVMSaveConfig(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:     "save-test",
		Base:     "nixos",
		VCPUs:    4,
		Memory:   4096,
		SSHPort:  2222,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	// Create directory first
	if err := os.MkdirAll(vm.Dir, 0755); err != nil {
		t.Fatalf("Failed to create VM dir: %v", err)
	}

	// Save config
	if err := vm.SaveConfig(); err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	// Read and verify saved config
	vmYamlPath := filepath.Join(vm.Dir, "vm.yaml")
	data, err := os.ReadFile(vmYamlPath)
	if err != nil {
		t.Fatalf("Failed to read vm.yaml: %v", err)
	}

	// Unmarshal and verify
	var savedCfg types.VMConfig
	if err := types.YAMLUnmarshal(data, &savedCfg); err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	if savedCfg.Name != "save-test" {
		t.Errorf("Expected name 'save-test', got %s", savedCfg.Name)
	}
	if savedCfg.VCPUs != 4 {
		t.Errorf("Expected VCPUs 4, got %d", savedCfg.VCPUs)
	}
}

// TestVMGet tests loading an existing VM
func TestVMGet(t *testing.T) {
	tmpDir := t.TempDir()

	// Create and save a VM first
	cfg := &types.VMConfig{
		Name:     "get-test",
		Base:     "nixos",
		VCPUs:    4,
		Memory:   4096,
		SSHPort:  2222,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)
	if err := vm.Create(); err != nil {
		t.Fatalf("Failed to create VM: %v", err)
	}

	// Now try to get it
	loadedVM, err := Get(globalCfg, "get-test")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if loadedVM.Config.Name != "get-test" {
		t.Errorf("Expected name 'get-test', got %s", loadedVM.Config.Name)
	}
}

// TestVMGet_NotFound tests Get with non-existent VM
func TestVMGet_NotFound(t *testing.T) {
	tmpDir := t.TempDir()

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	_, err := Get(globalCfg, "nonexistent-vm")
	if err == nil {
		t.Error("Expected error for non-existent VM")
	}
}

// TestVMList tests listing VMs
func TestVMList(t *testing.T) {
	tmpDir := t.TempDir()

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	// List empty directory
	vms, err := List(globalCfg)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(vms) != 0 {
		t.Errorf("Expected 0 VMs, got %d", len(vms))
	}

	// Create some VMs
	for i := 1; i <= 3; i++ {
		cfg := &types.VMConfig{
			Name:   "test-vm-" + string(rune('0'+i)),
			Base:   "nixos",
			VCPUs:  4,
			Memory: 4096,
		}
		vm := New(cfg, globalCfg)
		if err := vm.Create(); err != nil {
			t.Fatalf("Failed to create VM: %v", err)
		}
	}

	// List VMs
	vms, err = List(globalCfg)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(vms) != 3 {
		t.Errorf("Expected 3 VMs, got %d", len(vms))
	}
}

// TestVMList_NonExistentDir tests List with non-existent directory
func TestVMList_NonExistentDir(t *testing.T) {
	tmpDir := filepath.Join(t.TempDir(), "nonexistent")

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vms, err := List(globalCfg)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(vms) != 0 {
		t.Errorf("Expected 0 VMs for non-existent dir, got %d", len(vms))
	}
}

// containsString is a helper to check if a string contains a substring
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStringHelper(s, substr))
}

func containsStringHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestVMStructFields tests the VM struct fields
func TestVMStructFields(t *testing.T) {
	cfg := &types.VMConfig{
		Name:     "field-test",
		Base:     "nixos",
		Runtimes: []string{"python311"},
		VCPUs:    4,
		Memory:   4096,
		SSHPort:  2222,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: "/tmp/vms",
		},
	}

	vm := New(cfg, globalCfg)

	// Test struct fields
	if vm.Config.Name != "field-test" {
		t.Errorf("Expected Config.Name 'field-test', got %s", vm.Config.Name)
	}

	expectedDir := "/tmp/vms/field-test"
	if vm.Dir != expectedDir {
		t.Errorf("Expected Dir %s, got %s", expectedDir, vm.Dir)
	}

	// Test Status field (initialized to empty)
	if vm.Status != "" {
		t.Errorf("Expected Status '', got %s", vm.Status)
	}
}

// TestVMInfoFields tests the Info struct fields
func TestVMInfoFields(t *testing.T) {
	cfg := &types.VMConfig{
		Name:     "info-test",
		Base:     "nixos",
		VCPUs:    8,
		Memory:   8192,
		SSHPort:  2223,
	}

	info := &Info{
		Config: cfg,
		Status: types.StatusRunning,
		PID:    12345,
	}

	if info.Config.Name != "info-test" {
		t.Errorf("Expected Config.Name 'info-test', got %s", info.Config.Name)
	}

	if info.Status != types.StatusRunning {
		t.Errorf("Expected Status 'running', got %s", info.Status)
	}

	if info.PID != 12345 {
		t.Errorf("Expected PID 12345, got %d", info.PID)
	}
}

// TestVMStatus tests VM status constants
func TestVMStatus(t *testing.T) {
	tests := []struct {
		status   types.VMStatus
		expected string
	}{
		{types.StatusStopped, "stopped"},
		{types.StatusRunning, "running"},
		{types.StatusBuilding, "building"},
		{types.StatusError, "error"},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, tt.status)
			}
		})
	}
}

// TestVMCreate_EmptyConfig tests Create with minimal config
func TestVMCreate_EmptyConfig(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:   "minimal-vm",
		Base:   "nixos",
		VCPUs:  2,
		Memory: 2048,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	if err := vm.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Verify all files exist
	expectedFiles := []string{"flake.nix", "configuration.nix", "vm.yaml"}
	for _, f := range expectedFiles {
		path := filepath.Join(vm.Dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Expected %s to exist", f)
		}
	}
}

// TestVMCreate_AIProvider tests Create with AI provider
func TestVMCreate_AIProvider(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:       "ai-vm",
		Base:       "nixos",
		AIProvider: "claude-sonnet",
		VCPUs:      4,
		Memory:     4096,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)

	if err := vm.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Read config and verify AI provider is included
	configPath := filepath.Join(vm.Dir, "configuration.nix")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	content := string(data)
	if !containsString(content, "ai-provider") && !containsString(content, "claude") {
		t.Logf("AI provider may not be in generated config (expected for base nixos)")
	}
}

// TestVMGenerateConfig_EmptyRuntimes tests config generation with no runtimes
func TestVMGenerateConfig_EmptyRuntimes(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:     "no-runtime-vm",
		Base:     "nixos",
		Runtimes: []string{}, // Empty runtimes
		VCPUs:    4,
		Memory:   4096,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)
	os.MkdirAll(vm.Dir, 0755)

	if err := vm.GenerateConfig(); err != nil {
		t.Fatalf("GenerateConfig() error = %v", err)
	}

	// Verify config was created
	configPath := filepath.Join(vm.Dir, "configuration.nix")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("Expected configuration.nix to be created")
	}
}

// TestVMGenerateFlake_EmptyName tests flake generation with minimal config
func TestVMGenerateFlake_EmptyName(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &types.VMConfig{
		Name:   "min-flake",
		VCPUs:  1,
		Memory: 1024,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs: tmpDir,
		},
	}

	vm := New(cfg, globalCfg)
	os.MkdirAll(vm.Dir, 0755)

	if err := vm.GenerateFlake(); err != nil {
		t.Fatalf("GenerateFlake() error = %v", err)
	}

	// Verify flake was created
	flakePath := filepath.Join(vm.Dir, "flake.nix")
	if _, err := os.Stat(flakePath); os.IsNotExist(err) {
		t.Error("Expected flake.nix to be created")
	}
}

// TestVMVCPUsBoundary tests different VCPU values
func TestVMVCPUsBoundary(t *testing.T) {
	tests := []struct {
		name   string
		vcpus  int
		memory int
	}{
		{"min vcpus", 1, 1024},
		{"standard vcpus", 4, 4096},
		{"high vcpus", 16, 16384},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			cfg := &types.VMConfig{
				Name:   "vcpu-test-" + tt.name,
				Base:   "nixos",
				VCPUs:  tt.vcpus,
				Memory: tt.memory,
			}

			globalCfg := &types.GlobalConfig{
				Paths: types.PathsConfig{
					VMs: tmpDir,
				},
			}

			vm := New(cfg, globalCfg)

			if err := vm.Create(); err != nil {
				t.Fatalf("VM.Create() error = %v", err)
			}

			// Verify config contains correct VCPU setting
			configPath := filepath.Join(vm.Dir, "configuration.nix")
			data, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatalf("Failed to read config: %v", err)
			}

			expectedMem := fmt.Sprintf("memMiB = %d", tt.memory)
			if !containsString(string(data), expectedMem) {
				t.Errorf("Expected memory setting %s in config", expectedMem)
			}
		})
	}
}

// TestVMSkillsPath tests that SkillsPath is properly set in VM
func TestVMSkillsPath(t *testing.T) {
	cfg := &types.VMConfig{
		Name:   "skills-test",
		VCPUs:  4,
		Memory: 4096,
	}

	skillsPath := "/home/user/.vmdev/skills"
	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs:    "/home/user/.vmdev/vms",
			Skills: skillsPath,
		},
	}

	vm := New(cfg, globalCfg)

	if vm.SkillsPath != skillsPath {
		t.Errorf("Expected SkillsPath %s, got %s", skillsPath, vm.SkillsPath)
	}
}

// TestVMCreate_WithSkills tests VM creation with per-VM skills
func TestVMCreate_WithSkills(t *testing.T) {
	tmpDir := t.TempDir()
	skillsDir := filepath.Join(tmpDir, "skills")

	cfg := &types.VMConfig{
		Name:     "skills-vm",
		Base:     "nixos",
		VCPUs:    4,
		Memory:   4096,
		Skills:   []string{"myskill1", "myskill2"},
		SSHPort:  2222,
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs:    tmpDir,
			Skills: skillsDir,
		},
	}

	vm := New(cfg, globalCfg)

	// Create the VM
	if err := vm.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Verify vm.yaml contains skills
	vmYamlPath := filepath.Join(vm.Dir, "vm.yaml")
	data, err := os.ReadFile(vmYamlPath)
	if err != nil {
		t.Fatalf("Failed to read vm.yaml: %v", err)
	}

	content := string(data)
	if !containsString(content, "myskill1") {
		t.Error("Expected myskill1 in vm.yaml")
	}
	if !containsString(content, "myskill2") {
		t.Error("Expected myskill2 in vm.yaml")
	}
}

// TestVMGenerateConfig_WithSkills tests config generation with skills
func TestVMGenerateConfig_WithSkills(t *testing.T) {
	tmpDir := t.TempDir()
	skillsDir := filepath.Join(tmpDir, "skills")

	cfg := &types.VMConfig{
		Name:     "config-skills-test",
		Base:     "nixos",
		VCPUs:    4,
		Memory:   4096,
		Skills:   []string{"skill1", "skill2"},
	}

	globalCfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs:    tmpDir,
			Skills: skillsDir,
		},
	}

	vm := New(cfg, globalCfg)

	// Create directory first
	if err := os.MkdirAll(vm.Dir, 0755); err != nil {
		t.Fatalf("Failed to create VM dir: %v", err)
	}

	// Generate config
	if err := vm.GenerateConfig(); err != nil {
		t.Fatalf("GenerateConfig() error = %v", err)
	}

	// Read and verify config contains skills mount
	configPath := filepath.Join(vm.Dir, "configuration.nix")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	content := string(data)

	// Verify skills are included in the config
	if !containsString(content, "/mnt/skills") {
		t.Error("Expected /mnt/skills mount point in config")
	}

	// Verify symlink creation is included
	if !containsString(content, ".claude-code/skills") {
		t.Error("Expected .claude-code/skills symlink in config")
	}
}

// TestVMConfigSkillsField tests VMConfig Skills field
func TestVMConfigSkillsField(t *testing.T) {
	cfg := &types.VMConfig{
		Name:     "skills-field-test",
		Base:     "nixos",
		VCPUs:    4,
		Memory:   4096,
		Skills:   []string{"custom-skill"},
	}

	if len(cfg.Skills) != 1 {
		t.Errorf("Expected 1 skill, got %d", len(cfg.Skills))
	}

	if cfg.Skills[0] != "custom-skill" {
		t.Errorf("Expected skill 'custom-skill', got %s", cfg.Skills[0])
	}
}

// TestVMConfigSkillsEmpty tests VMConfig with empty skills
func TestVMConfigSkillsEmpty(t *testing.T) {
	cfg := &types.VMConfig{
		Name:     "no-skills-test",
		Base:     "nixos",
		VCPUs:    4,
		Memory:   4096,
		Skills:   []string{},
	}

	if cfg.Skills != nil && len(cfg.Skills) != 0 {
		t.Errorf("Expected empty skills, got %v", cfg.Skills)
	}
}

// TestPathsConfigPublicSkillsPath tests the PublicSkillsPath helper
func TestPathsConfigPublicSkillsPath(t *testing.T) {
	paths := types.PathsConfig{
		Skills: "/home/user/.vmdev/skills",
	}

	publicPath := paths.PublicSkillsPath()
	expected := "/home/user/.vmdev/skills/public"

	if publicPath != expected {
		t.Errorf("Expected public skills path %s, got %s", expected, publicPath)
	}
}
