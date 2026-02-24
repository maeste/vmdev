package types

import (
	"testing"
	"time"
)

func TestVMConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  VMConfig
	}{
		{
			name: "basic config",
			cfg: VMConfig{
				Name:     "test-vm",
				Base:     "nixos",
				VCPUs:    4,
				Memory:   4096,
				SSHPort:  2222,
				Created:  time.Now(),
			},
		},
		{
			name: "config with runtimes",
			cfg: VMConfig{
				Name:     "dev-vm",
				Base:     "nixos",
				Runtimes: []string{"python311", "nodejs20"},
				VCPUs:    8,
				Memory:   8192,
				SSHPort:  2223,
				Created:  time.Now(),
			},
		},
		{
			name: "config with AI provider",
			cfg: VMConfig{
				Name:       "ai-vm",
				Base:       "nixos",
				AIProvider: "claude-sonnet",
				VCPUs:      4,
				Memory:     4096,
				SSHPort:    2224,
				Created:    time.Now(),
			},
		},
		{
			name: "full config",
			cfg: VMConfig{
				Name:       "full-vm",
				Base:       "nixos",
				Runtimes:   []string{"python311", "nodejs20", "go1.21"},
				AIProvider: "gpt-4",
				VCPUs:      8,
				Memory:     16384,
				SSHPort:    2225,
				Created:    time.Now(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cfg.Name == "" {
				t.Error("VMConfig name should not be empty")
			}
			if tt.cfg.VCPUs <= 0 {
				t.Error("VMConfig VCPUs should be positive")
			}
			if tt.cfg.Memory <= 0 {
				t.Error("VMConfig Memory should be positive")
			}
			if tt.cfg.SSHPort < 0 || tt.cfg.SSHPort > 65535 {
				t.Error("VMConfig SSHPort should be valid port")
			}
		})
	}
}

func TestGlobalConfig(t *testing.T) {
	cfg := GlobalConfig{
		Version: "1.0",
		Paths: PathsConfig{
			Projects:  "/home/user/projects",
			Templates: "/home/user/.vmdev/templates",
			VMs:       "/home/user/.vmdev/vms",
			Secrets:   "/home/user/.vmdev/secrets",
		},
		Defaults: DefaultsConfig{
			BaseTemplate: "nixos",
			VCPUs:        4,
			Memory:       4096,
		},
	}

	if cfg.Version == "" {
		t.Error("GlobalConfig version should not be empty")
	}
	if cfg.Paths.Projects == "" {
		t.Error("GlobalConfig paths.projects should not be empty")
	}
	if cfg.Defaults.VCPUs <= 0 {
		t.Error("GlobalConfig defaults.VCPUs should be positive")
	}
}

func TestPathsConfig(t *testing.T) {
	tests := []struct {
		name   string
		paths  PathsConfig
		expect func(*testing.T, PathsConfig)
	}{
		{
			name: "absolute paths",
			paths: PathsConfig{
				Projects:  "/home/user/projects",
				Templates: "/home/user/.vmdev/templates",
				VMs:       "/home/user/.vmdev/vms",
				Secrets:   "/home/user/.vmdev/secrets",
			},
			expect: func(t *testing.T, p PathsConfig) {
				if p.Projects == "" {
					t.Error("Projects should not be empty")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.expect(t, tt.paths)
		})
	}
}

func TestDefaultsConfig(t *testing.T) {
	cfg := DefaultsConfig{
		BaseTemplate: "nixos",
		VCPUs:        4,
		Memory:       4096,
	}

	if cfg.BaseTemplate == "" {
		t.Error("BaseTemplate should not be empty")
	}
	if cfg.VCPUs <= 0 {
		t.Error("VCPUs should be positive")
	}
	if cfg.Memory <= 0 {
		t.Error("Memory should be positive")
	}
}

func TestTemplate(t *testing.T) {
	tests := []struct {
		name     string
		template Template
	}{
		{
			name: "basic template",
			template: Template{
				Name:        "nixos",
				Category:    "base",
				Description: "Basic NixOS configuration",
			},
		},
		{
			name: "template with requirements",
			template: Template{
				Name:         "python311",
				Category:     "runtimes",
				Description:  "Python 3.11 runtime",
				Requirements: []string{"nix", "git"},
			},
		},
		{
			name: "template with variables",
			template: Template{
				Name:        "custom",
				Category:    "base",
				Description: "Custom configuration",
				Variables: map[string]string{
					"hostname": "my-vm",
					"timezone": "UTC",
				},
			},
		},
		{
			name: "template with runtimes",
			template: Template{
				Name:     "full-dev",
				Category: "runtimes",
				Runtimes: []string{"python311", "nodejs20"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.template.Name == "" {
				t.Error("Template name should not be empty")
			}
			if tt.template.Category == "" {
				t.Error("Template category should not be empty")
			}
		})
	}
}

func TestVMStatus(t *testing.T) {
	tests := []struct {
		status   VMStatus
		expected string
	}{
		{StatusStopped, "stopped"},
		{StatusRunning, "running"},
		{StatusBuilding, "building"},
		{StatusError, "error"},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, tt.status)
			}
		})
	}
}

func TestVMInfo(t *testing.T) {
	cfg := VMConfig{
		Name:     "test-vm",
		VCPUs:    4,
		Memory:   4096,
		SSHPort:  2222,
		Created:  time.Now(),
	}

	info := VMInfo{
		Config:  cfg,
		Status:  StatusRunning,
		PID:     12345,
		Uptime:  time.Hour,
	}

	if info.Config.Name != "test-vm" {
		t.Errorf("Expected name 'test-vm', got %s", info.Config.Name)
	}
	if info.Status != StatusRunning {
		t.Errorf("Expected status 'running', got %s", info.Status)
	}
	if info.PID != 12345 {
		t.Errorf("Expected PID 12345, got %d", info.PID)
	}
}

func TestRuntime(t *testing.T) {
	tests := []struct {
		name    string
		runtime Runtime
	}{
		{
			name: "python runtime",
			runtime: Runtime{
				Name:        "python311",
				Description: "Python 3.11 interpreter",
				Packages:    []string{"python311", "pip"},
			},
		},
		{
			name: "nodejs runtime",
			runtime: Runtime{
				Name:        "nodejs20",
				Description: "Node.js 20 runtime",
				Packages:    []string{"nodejs_20", "npm"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.runtime.Name == "" {
				t.Error("Runtime name should not be empty")
			}
			if len(tt.runtime.Packages) == 0 {
				t.Error("Runtime should have at least one package")
			}
		})
	}
}

func TestAIProviderConfig(t *testing.T) {
	provider := AIProviderConfig{
		Name:       "claude-sonnet",
		Model:      "claude-3-sonnet-20240229",
		APIKeyPath: "/home/user/.api/claude.key",
	}

	if provider.Name == "" {
		t.Error("AIProvider name should not be empty")
	}
	if provider.Model == "" {
		t.Error("AIProvider model should not be empty")
	}
}

func TestYAMLUnmarshal(t *testing.T) {
	yamlData := []byte(`
name: test-vm
base: nixos
vcpus: 4
memory: 4096
ssh_port: 2222
`)

	var cfg VMConfig
	err := YAMLUnmarshal(yamlData, &cfg)
	if err != nil {
		t.Fatalf("YAMLUnmarshal error = %v", err)
	}

	if cfg.Name != "test-vm" {
		t.Errorf("Expected name 'test-vm', got %s", cfg.Name)
	}
	if cfg.Base != "nixos" {
		t.Errorf("Expected base 'nixos', got %s", cfg.Base)
	}
	if cfg.VCPUs != 4 {
		t.Errorf("Expected VCPUs 4, got %d", cfg.VCPUs)
	}
	if cfg.Memory != 4096 {
		t.Errorf("Expected Memory 4096, got %d", cfg.Memory)
	}
	if cfg.SSHPort != 2222 {
		t.Errorf("Expected SSHPort 2222, got %d", cfg.SSHPort)
	}
}

func TestYAMLMarshal(t *testing.T) {
	cfg := VMConfig{
		Name:     "test-vm",
		Base:     "nixos",
		VCPUs:    4,
		Memory:   4096,
		SSHPort:  2222,
		Created:  time.Now(),
	}

	data, err := YAMLMarshal(cfg)
	if err != nil {
		t.Fatalf("YAMLMarshal error = %v", err)
	}

	if len(data) == 0 {
		t.Error("YAMLMarshal should return non-empty data")
	}

	// Verify it's valid YAML by unmarshaling back
	var cfg2 VMConfig
	if err := YAMLUnmarshal(data, &cfg2); err != nil {
		t.Fatalf("Unmarshal of marshaled data failed: %v", err)
	}

	if cfg2.Name != cfg.Name {
		t.Errorf("Name mismatch: got %s, want %s", cfg2.Name, cfg.Name)
	}
}

func TestYAMLUnmarshal_InvalidData(t *testing.T) {
	invalidYAML := []byte(`name: test-vm
vcpus: not-a-number
`)

	var cfg VMConfig
	err := YAMLUnmarshal(invalidYAML, &cfg)
	if err == nil {
		t.Error("Expected error for invalid YAML data")
	}
}

func TestYAMLMarshal_EmptyConfig(t *testing.T) {
	cfg := VMConfig{}

	data, err := YAMLMarshal(cfg)
	if err != nil {
		t.Fatalf("YAMLMarshal error = %v", err)
	}

	// Should still produce valid YAML
	var cfg2 VMConfig
	if err := YAMLUnmarshal(data, &cfg2); err != nil {
		t.Fatalf("Unmarshal of empty config failed: %v", err)
	}
}
