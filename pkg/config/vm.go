package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// VMConfig represents the configuration for a VM
type VMConfig struct {
	Name       string         `json:"name"`
	Template   string         `json:"template"`
	VCPUs     int            `json:"vcpus"`
	Memory    int            `json:"memory_mib"`
	SSHPort   int            `json:"ssh_port"`
	State     string         `json:"state"`
	IP        string         `json:"ip"`
	Created   time.Time      `json:"created"`
	LastBoot  time.Time      `json:"last_boot"`
	Credentials *VMCredentials `json:"credentials,omitempty"`
}

// DefaultVMConfig returns a VMConfig with default values
func DefaultVMConfig(name, template string) *VMConfig {
	return &VMConfig{
		Name:        name,
		Template:    template,
		VCPUs:       1,
		Memory:      512,
		SSHPort:     2222,
		State:       "created",
		IP:          "",
		Created:     time.Now(),
		Credentials: DefaultVMCredentials(),
	}
}

// Save saves the VMConfig to a JSON file
func (v *VMConfig) Save(dir string) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	path := fmt.Sprintf("%s/config.json", dir)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// Load loads a VMConfig from a JSON file
func LoadVMConfig(dir string) (*VMConfig, error) {
	path := fmt.Sprintf("%s/config.json", dir)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg VMConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}
