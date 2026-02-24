package wizard

import (
	"testing"
)

func TestValidateVMName(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		// Valid names
		{"vm1", false},
		{"my-vm", false},
		{"TestVM", false},
		{"dev-machine-123", false},
		{"a", false},
		{"ab", false},
		{"abc", false},
		{"a1", false},
		{"a-b-c", false},

		// Invalid names
		{"", true},        // empty
		{"1vm", true},     // starts with number
		{"-vm", true},     // starts with dash
		{"_vm", true},     // starts with underscore
		{"vm_name", true}, // contains underscore
		{"vm name", true}, // contains space
		{"vm.name", true}, // contains dot
		{"myvm123456789012345678901234567890", true}, // too long (>32)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateVMName(tt.name)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateVMName() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAvailableRuntimes(t *testing.T) {
	// Verify that default runtimes are defined
	if len(AvailableRuntimes) == 0 {
		t.Error("AvailableRuntimes should not be empty")
	}

	// Check for expected runtimes
	expected := []string{"python311", "nodejs20", "go1.21"}
	for _, exp := range expected {
		found := false
		for _, r := range AvailableRuntimes {
			if r == exp {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected runtime %q not found in AvailableRuntimes", exp)
		}
	}
}

func TestAvailableAIProviders(t *testing.T) {
	// Verify that default AI providers are defined
	if len(AvailableAIProviders) == 0 {
		t.Error("AvailableAIProviders should not be empty")
	}

	// Check for expected providers
	expected := []string{"claude-sonnet", "gpt-4", "none"}
	for _, exp := range expected {
		found := false
		for _, p := range AvailableAIProviders {
			if p == exp {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected AI provider %q not found in AvailableAIProviders", exp)
		}
	}
}

func TestDefaultValues(t *testing.T) {
	// Test default resource values
	if DefaultVCPUs <= 0 {
		t.Error("DefaultVCPUs should be positive")
	}
	if DefaultMemoryMB <= 0 {
		t.Error("DefaultMemoryMB should be positive")
	}

	// Test min/max values
	if MinVCPUs <= 0 {
		t.Error("MinVCPUs should be positive")
	}
	if MaxVCPUs < MinVCPUs {
		t.Error("MaxVCPUs should be >= MinVCPUs")
	}
	if MinMemoryMB <= 0 {
		t.Error("MinMemoryMB should be positive")
	}
	if MaxMemoryMB < MinMemoryMB {
		t.Error("MaxMemoryMB should be >= MinMemoryMB")
	}

	// Verify default values are within range
	if DefaultVCPUs < MinVCPUs || DefaultVCPUs > MaxVCPUs {
		t.Errorf("DefaultVCPUs (%d) should be between %d and %d", DefaultVCPUs, MinVCPUs, MaxVCPUs)
	}
	if DefaultMemoryMB < MinMemoryMB || DefaultMemoryMB > MaxMemoryMB {
		t.Errorf("DefaultMemoryMB (%d) should be between %d and %d", DefaultMemoryMB, MinMemoryMB, MaxMemoryMB)
	}
}

func TestConfigToVMConfig(t *testing.T) {
	wizConfig := &Config{
		Name:       "test-vm",
		Base:       "minimal",
		Runtimes:   []string{"python311", "nodejs20"},
		AIProvider: "claude-sonnet",
		VCPUs:      4,
		Memory:     4096,
	}

	vmConfig := wizConfig.ToVMConfig()

	if vmConfig.Name != wizConfig.Name {
		t.Errorf("Name mismatch: got %q, want %q", vmConfig.Name, wizConfig.Name)
	}
	if vmConfig.Base != wizConfig.Base {
		t.Errorf("Base mismatch: got %q, want %q", vmConfig.Base, wizConfig.Base)
	}
	if len(vmConfig.Runtimes) != len(wizConfig.Runtimes) {
		t.Errorf("Runtimes length mismatch: got %d, want %d", len(vmConfig.Runtimes), len(wizConfig.Runtimes))
	}
	if vmConfig.AIProvider != wizConfig.AIProvider {
		t.Errorf("AIProvider mismatch: got %q, want %q", vmConfig.AIProvider, wizConfig.AIProvider)
	}
	if vmConfig.VCPUs != wizConfig.VCPUs {
		t.Errorf("VCPUs mismatch: got %d, want %d", vmConfig.VCPUs, wizConfig.VCPUs)
	}
	if vmConfig.Memory != wizConfig.Memory {
		t.Errorf("Memory mismatch: got %d, want %d", vmConfig.Memory, wizConfig.Memory)
	}
	if vmConfig.SSHPort != 0 {
		t.Errorf("SSHPort should be 0, got %d", vmConfig.SSHPort)
	}
	// Note: Created is set in cmd, not in ToVMConfig(), so we don't test it here
}
