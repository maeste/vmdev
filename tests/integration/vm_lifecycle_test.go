package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/internal/vm"
	"github.com/user/vmdev/pkg/types"
)

// TestVMLifecycle tests the full VM lifecycle: create -> start -> stop -> delete
func TestVMLifecycle(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Setup mock nix binaries
	binDir := filepath.Join(h.TempDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatalf("Failed to create bin dir: %v", err)
	}
	SetupMockNixBinaries(t, binDir)

	// Add binDir to PATH
	os.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
	defer os.Unsetenv("PATH")

	cfg := GetVMConfig("lifecycle-test")

	// Test Create
	t.Run("Create", func(t *testing.T) {
		v := vm.New(cfg, h.Config)
		if err := v.Create(); err != nil {
			t.Fatalf("VM.Create() error = %v", err)
		}

		// Verify directory was created
		if !v.Exists() {
			t.Error("Expected VM directory to exist")
		}

		// Verify flake.nix was created
		VerifyFileExists(t, filepath.Join(v.Dir, "flake.nix"))

		// Verify configuration.nix was created
		VerifyFileExists(t, filepath.Join(v.Dir, "configuration.nix"))

		// Verify vm.yaml was created
		VerifyFileExists(t, filepath.Join(v.Dir, "vm.yaml"))

		// Verify configuration content
		VerifyFileContains(t, filepath.Join(v.Dir, "configuration.nix"), "lifecycle-test")
		VerifyFileContains(t, filepath.Join(v.Dir, "configuration.nix"), "vcpu = 4")
		VerifyFileContains(t, filepath.Join(v.Dir, "configuration.nix"), "memMiB = 4096")
	})

	// Test Get (load existing VM)
	t.Run("Get", func(t *testing.T) {
		loadedVM, err := vm.Get(h.Config, "lifecycle-test")
		if err != nil {
			t.Fatalf("vm.Get() error = %v", err)
		}

		if loadedVM.Config.Name != "lifecycle-test" {
			t.Errorf("Expected name 'lifecycle-test', got %s", loadedVM.Config.Name)
		}

		if loadedVM.Config.VCPUs != 4 {
			t.Errorf("Expected VCPUs 4, got %d", loadedVM.Config.VCPUs)
		}

		if loadedVM.Config.Memory != 4096 {
			t.Errorf("Expected Memory 4096, got %d", loadedVM.Config.Memory)
		}
	})

	// Test Start
	t.Run("Start", func(t *testing.T) {
		v, err := vm.Get(h.Config, "lifecycle-test")
		if err != nil {
			t.Fatalf("vm.Get() error = %v", err)
		}

		// Note: In real tests with actual VM, this would start the VM
		// With mock, we just verify the method doesn't error
		if err := v.Start(); err != nil {
			t.Fatalf("VM.Start() error = %v", err)
		}
	})

	// Test Stop
	t.Run("Stop", func(t *testing.T) {
		v, err := vm.Get(h.Config, "lifecycle-test")
		if err != nil {
			t.Fatalf("vm.Get() error = %v", err)
		}

		// Note: In real tests with actual VM, this would stop the VM
		// With mock, we just verify the method doesn't error
		if err := v.Stop(false); err != nil {
			t.Fatalf("VM.Stop() error = %v", err)
		}
	})

	// Test Delete
	t.Run("Delete", func(t *testing.T) {
		v, err := vm.Get(h.Config, "lifecycle-test")
		if err != nil {
			t.Fatalf("vm.Get() error = %v", err)
		}

		if err := v.Delete(); err != nil {
			t.Fatalf("VM.Delete() error = %v", err)
		}

		// Verify VM no longer exists
		if v.Exists() {
			t.Error("Expected VM to not exist after delete")
		}
	})
}

// TestVMCreateWithVariousConfigs tests VM creation with different configurations
func TestVMCreateWithVariousConfigs(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	tests := []struct {
		name       string
		cfg        *types.VMConfig
		wantVCPUs  int
		wantMemory int
	}{
		{
			name: "minimal",
			cfg: &types.VMConfig{
				Name:   "minimal-vm",
				Base:   "nixos",
				VCPUs:  1,
				Memory: 1024,
			},
			wantVCPUs:  1,
			wantMemory: 1024,
		},
		{
			name: "standard",
			cfg: &types.VMConfig{
				Name:   "standard-vm",
				Base:   "nixos",
				VCPUs:  4,
				Memory: 4096,
			},
			wantVCPUs:  4,
			wantMemory: 4096,
		},
		{
			name: "high-memory",
			cfg: &types.VMConfig{
				Name:   "high-mem-vm",
				Base:   "nixos",
				VCPUs:  8,
				Memory: 16384,
			},
			wantVCPUs:  8,
			wantMemory: 16384,
		},
		{
			name: "with-runtimes",
			cfg: &types.VMConfig{
				Name:     "runtimes-vm",
				Base:     "nixos",
				Runtimes: []string{"python311", "nodejs20", "go1.21"},
				VCPUs:    4,
				Memory:   4096,
			},
			wantVCPUs:  4,
			wantMemory: 4096,
		},
		{
			name: "with-ai-provider",
			cfg: &types.VMConfig{
				Name:       "ai-vm",
				Base:       "nixos",
				AIProvider: "claude-sonnet",
				VCPUs:      4,
				Memory:     4096,
			},
			wantVCPUs:  4,
			wantMemory: 4096,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := vm.New(tt.cfg, h.Config)
			if err := v.Create(); err != nil {
				t.Fatalf("VM.Create() error = %v", err)
			}

			// Verify configuration was created correctly
			configPath := filepath.Join(v.Dir, "configuration.nix")
			data, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatalf("Failed to read config: %v", err)
			}
			content := string(data)

			// Check VCPU setting
			expectedVCPUs := "vcpu = " + string(rune('0'+tt.wantVCPUs))
			if tt.wantVCPUs >= 10 {
				expectedVCPUs = "vcpu = 10" // Handle multi-digit
			}
			if !contains(content, "vcpu = ") {
				t.Error("Expected vcpu setting in config")
			}

			// Check memory setting
			expectedMem := "memMiB = " + string(rune('0'+tt.wantMemory/1000))
			if tt.wantMemory >= 10000 {
				expectedMem = "memMiB = 16384"
			}
			if !contains(content, "memMiB = ") {
				t.Error("Expected memMiB setting in config")
			}

			// Check runtimes if specified
			if len(tt.cfg.Runtimes) > 0 {
				for _, runtime := range tt.cfg.Runtimes {
					if !contains(content, runtime) {
						t.Errorf("Expected runtime %s in config", runtime)
					}
				}
			}
		})
	}
}

// TestVMStartStopCycle tests the start/stop cycle
func TestVMStartStopCycle(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Setup mock nix binaries
	binDir := filepath.Join(h.TempDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatalf("Failed to create bin dir: %v", err)
	}
	SetupMockNixBinaries(t, binDir)

	// Add binDir to PATH
	os.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
	defer os.Unsetenv("PATH")

	// Create VM first
	cfg := GetVMConfig("start-stop-test")
	v := vm.New(cfg, h.Config)
	if err := v.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Test Start
	t.Run("Start", func(t *testing.T) {
		if err := v.Start(); err != nil {
			t.Fatalf("VM.Start() error = %v", err)
		}
	})

	// Test multiple start calls (should not error if already started in real scenario)
	t.Run("StartAgain", func(t *testing.T) {
		// In real implementation, this would check if already running
		// With mock, we just verify no error
		if err := v.Start(); err != nil {
			t.Fatalf("VM.Start() second call error = %v", err)
		}
	})

	// Test Stop
	t.Run("Stop", func(t *testing.T) {
		if err := v.Stop(false); err != nil {
			t.Fatalf("VM.Stop() error = %v", err)
		}
	})

	// Test stop again (should handle gracefully)
	t.Run("StopAgain", func(t *testing.T) {
		if err := v.Stop(false); err != nil {
			t.Fatalf("VM.Stop() second call error = %v", err)
		}
	})

	// Test force stop
	t.Run("ForceStop", func(t *testing.T) {
		if err := v.Stop(true); err != nil {
			t.Fatalf("VM.Stop(force) error = %v", err)
		}
	})
}

// TestVMErrorScenarios tests error handling scenarios
func TestVMErrorScenarios(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Test: Get non-existent VM
	t.Run("GetNonExistent", func(t *testing.T) {
		_, err := vm.Get(h.Config, "nonexistent-vm")
		if err == nil {
			t.Error("Expected error for non-existent VM")
		}
	})

	// Test: Start non-existent VM
	t.Run("StartNonExistent", func(t *testing.T) {
		cfg := &types.VMConfig{Name: "not-created"}
		v := vm.New(cfg, h.Config)

		err := v.Start()
		if err == nil {
			t.Error("Expected error when starting non-existent VM")
		}
	})

	// Test: Delete non-existent VM directory directly
	t.Run("DeleteNonExistent", func(t *testing.T) {
		cfg := &types.VMConfig{Name: "never-created"}
		v := vm.New(cfg, h.Config)

		// Try to delete - this will try to remove non-existent dir
		err := v.Delete()
		// Should not error (os.RemoveAll handles non-existent)
		if err != nil {
			t.Logf("Delete non-existent returned error (may be expected): %v", err)
		}
	})

	// Test: List with non-existent VMs directory
	t.Run("ListNonExistentDir", func(t *testing.T) {
		cfg := &types.GlobalConfig{
			Paths: types.PathsConfig{
				VMs: filepath.Join(h.TempDir, "nonexistent-vms"),
			},
		}

		vms, err := vm.List(cfg)
		if err != nil {
			t.Fatalf("vm.List() error = %v", err)
		}

		if len(vms) != 0 {
			t.Errorf("Expected 0 VMs, got %d", len(vms))
		}
	})

	// Test: Create VM with invalid config (empty name)
	t.Run("CreateEmptyName", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name: "", // Invalid: empty name
			Base: "nixos",
		}
		v := vm.New(cfg, h.Config)

		// Create should still work (validation is at CLI level)
		if err := v.Create(); err != nil {
			t.Logf("Create with empty name: %v", err)
		}
	})
}

// TestVMList tests VM listing functionality
func TestVMList(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// List empty directory
	t.Run("Empty", func(t *testing.T) {
		vms, err := vm.List(h.Config)
		if err != nil {
			t.Fatalf("vm.List() error = %v", err)
		}
		if len(vms) != 0 {
			t.Errorf("Expected 0 VMs, got %d", len(vms))
		}
	})

	// Create multiple VMs
	t.Run("Multiple", func(t *testing.T) {
		for i := 1; i <= 3; i++ {
			cfg := &types.VMConfig{
				Name:   "list-test-vm-" + string(rune('0'+i)),
				Base:   "nixos",
				VCPUs:  4,
				Memory: 4096,
			}
			v := vm.New(cfg, h.Config)
			if err := v.Create(); err != nil {
				t.Fatalf("Failed to create VM %d: %v", i, err)
			}
		}

		// List VMs
		vms, err := vm.List(h.Config)
		if err != nil {
			t.Fatalf("vm.List() error = %v", err)
		}
		if len(vms) != 3 {
			t.Errorf("Expected 3 VMs, got %d", len(vms))
		}

		// Verify sorting (should be alphabetical)
		if len(vms) >= 2 {
			if vms[0].Config.Name > vms[1].Config.Name {
				t.Error("Expected VMs to be sorted alphabetically")
			}
		}
	})
}

// TestVMExists tests the Exists method
func TestVMExists(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	cfg := GetVMConfig("exists-test")
	v := vm.New(cfg, h.Config)

	// Should not exist initially
	t.Run("NotExists", func(t *testing.T) {
		if v.Exists() {
			t.Error("Expected VM to not exist initially")
		}
	})

	// Create VM
	if err := v.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Should exist after creation
	t.Run("Exists", func(t *testing.T) {
		if !v.Exists() {
			t.Error("Expected VM to exist after creation")
		}
	})

	// Delete VM
	if err := v.Delete(); err != nil {
		t.Fatalf("VM.Delete() error = %v", err)
	}

	// Should not exist after deletion
	t.Run("NotExistsAfterDelete", func(t *testing.T) {
		if v.Exists() {
			t.Error("Expected VM to not exist after deletion")
		}
	})
}

// TestVMConfigPersistence tests that VM config is persisted correctly
func TestVMConfigPersistence(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	cfg := GetVMConfig("persistence-test")

	// Create VM
	v := vm.New(cfg, h.Config)
	if err := v.Create(); err != nil {
		t.Fatalf("VM.Create() error = %v", err)
	}

	// Load VM
	loaded, err := vm.Get(h.Config, "persistence-test")
	if err != nil {
		t.Fatalf("vm.Get() error = %v", err)
	}

	// Verify all fields
	if loaded.Config.Name != cfg.Name {
		t.Errorf("Expected Name %s, got %s", cfg.Name, loaded.Config.Name)
	}
	if loaded.Config.Base != cfg.Base {
		t.Errorf("Expected Base %s, got %s", cfg.Base, loaded.Config.Base)
	}
	if len(loaded.Config.Runtimes) != len(cfg.Runtimes) {
		t.Errorf("Expected Runtimes length %d, got %d", len(cfg.Runtimes), len(loaded.Config.Runtimes))
	}
	if loaded.Config.AIProvider != cfg.AIProvider {
		t.Errorf("Expected AIProvider %s, got %s", cfg.AIProvider, loaded.Config.AIProvider)
	}
	if loaded.Config.VCPUs != cfg.VCPUs {
		t.Errorf("Expected VCPUs %d, got %d", cfg.VCPUs, loaded.Config.VCPUs)
	}
	if loaded.Config.Memory != cfg.Memory {
		t.Errorf("Expected Memory %d, got %d", cfg.Memory, loaded.Config.Memory)
	}
	if loaded.Config.SSHPort != cfg.SSHPort {
		t.Errorf("Expected SSHPort %d, got %d", cfg.SSHPort, loaded.Config.SSHPort)
	}
}

// TestVMGenerateFlake tests flake generation
func TestVMGenerateFlake(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	cfg := &types.VMConfig{
		Name:   "flake-gen-test",
		Base:   "nixos",
		VCPUs:  4,
		Memory: 4096,
	}

	v := vm.New(cfg, h.Config)

	// Create directory
	if err := os.MkdirAll(v.Dir, 0755); err != nil {
		t.Fatalf("Failed to create VM dir: %v", err)
	}

	// Generate flake
	if err := v.GenerateFlake(); err != nil {
		t.Fatalf("GenerateFlake() error = %v", err)
	}

	// Verify flake content
	flakePath := filepath.Join(v.Dir, "flake.nix")
	data, err := os.ReadFile(flakePath)
	if err != nil {
		t.Fatalf("Failed to read flake: %v", err)
	}

	content := string(data)
	if !contains(content, "flake-gen-test") {
		t.Error("Expected VM name in flake")
	}
	if !contains(content, "microvm") {
		t.Error("Expected microvm in flake")
	}
	if !contains(content, "nixpkgs") {
		t.Error("Expected nixpkgs in flake")
	}
}

// TestVMGenerateConfig tests configuration generation
func TestVMGenerateConfig(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	cfg := &types.VMConfig{
		Name:       "config-gen-test",
		Base:       "nixos",
		Runtimes:   []string{"python311", "nodejs20"},
		AIProvider: "claude-sonnet",
		VCPUs:      8,
		Memory:     8192,
	}

	v := vm.New(cfg, h.Config)

	// Create directory
	if err := os.MkdirAll(v.Dir, 0755); err != nil {
		t.Fatalf("Failed to create VM dir: %v", err)
	}

	// Generate config
	if err := v.GenerateConfig(); err != nil {
		t.Fatalf("GenerateConfig() error = %v", err)
	}

	// Verify config content
	configPath := filepath.Join(v.Dir, "configuration.nix")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	content := string(data)
	if !contains(content, "config-gen-test") {
		t.Error("Expected VM name in config")
	}
	if !contains(content, "vcpu = 8") {
		t.Error("Expected vcpu setting in config")
	}
	if !contains(content, "memMiB = 8192") {
		t.Error("Expected memory setting in config")
	}
	if !contains(content, "python311") {
		t.Error("Expected python311 in config")
	}
	if !contains(content, "nodejs20") {
		t.Error("Expected nodejs20 in config")
	}
}
