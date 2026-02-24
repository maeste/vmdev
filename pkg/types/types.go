// Package types defines the core data structures used throughout vmdev.
// These types represent VM configurations, global settings, and template definitions.
package types

import (
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// YAMLUnmarshal parses YAML data into a struct
func YAMLUnmarshal(data []byte, v interface{}) error {
	return yaml.Unmarshal(data, v)
}

// YAMLMarshal serializes a struct to YAML
func YAMLMarshal(v interface{}) ([]byte, error) {
	return yaml.Marshal(v)
}

// VMConfig represents the configuration for a single virtual machine.
// It contains all settings needed to create and manage a microVM instance.
type VMConfig struct {
	// Name is the unique identifier for the VM.
	Name string `yaml:"name"`

	// Base specifies the base NixOS template to use.
	Base string `yaml:"base"`

	// Runtimes lists the development runtimes to install (e.g., "python311", "nodejs20").
	Runtimes []string `yaml:"runtimes,omitempty"`

	// AIProvider specifies the AI assistant integration (e.g., "claude-sonnet", "gpt-4").
	AIProvider string `yaml:"ai_provider,omitempty"`

	// VCPUs is the number of virtual CPUs allocated to the VM.
	VCPUs int `yaml:"vcpus"`

	// Memory is the amount of RAM in megabytes allocated to the VM.
	Memory int `yaml:"memory"`

	// SSHPort is the host port for SSH access to the VM.
	SSHPort int `yaml:"ssh_port"`

	// Created is the timestamp when the VM was created.
	Created time.Time `yaml:"created"`

	// Skills lists the per-VM skills to mount (skill names from ~/.vmdev/skills/).
	// Public skills from ~/.vmdev/skills/public are mounted in all VMs.
	// Private skills are only mounted in VMs that specify them.
	Skills []string `yaml:"skills,omitempty"`

	// Shares lists additional shared directories between host and VM.
	Shares []ShareConfig `yaml:"shares,omitempty"`

	// Claude is the Claude configuration to share with the VM.
	Claude *ClaudeShareConfig `yaml:"claude,omitempty"`

	// SSHAuthorizedKeys is a list of SSH public keys to add to the VM's authorized_keys.
	// If empty, no SSH keys will be configured (VM will not be accessible via SSH).
	SSHAuthorizedKeys []string `yaml:"ssh_authorized_keys,omitempty"`
}

// GlobalConfig represents the global configuration for vmdev.
// It contains version information, path settings, and default values.
type GlobalConfig struct {
	// Version is the configuration file format version.
	Version string `yaml:"version"`

	// Paths contains the directory paths used by vmdev.
	Paths PathsConfig `yaml:"paths"`

	// Defaults contains the default values for new VM creation.
	Defaults DefaultsConfig `yaml:"defaults"`
}

// PathsConfig defines the directory paths used by vmdev.
// All paths can be either absolute or relative to the user's home directory.
type PathsConfig struct {
	// Projects is the path to the shared projects directory.
	// This directory is mounted read-write in all VMs.
	Projects string `yaml:"projects"`

	// Templates is the path to the VM templates directory.
	Templates string `yaml:"templates"`

	// VMs is the path where VM configurations are stored.
	VMs string `yaml:"vms"`

	// Secrets is the path where encrypted secrets are stored.
	Secrets string `yaml:"secrets"`

	// Skills is the path where shared skills are stored.
	Skills string `yaml:"skills"`
}

// PublicSkillsPath returns the path to public skills (skills mounted in all VMs).
func (p *PathsConfig) PublicSkillsPath() string {
	return filepath.Join(p.Skills, "public")
}

// DefaultsConfig defines the default values used when creating new VMs.
// These values can be overridden on a per-VM basis.
type DefaultsConfig struct {
	// BaseTemplate is the default NixOS base template.
	BaseTemplate string `yaml:"base_template"`

	// VCPUs is the default number of virtual CPUs.
	VCPUs int `yaml:"vcpu"`

	// Memory is the default RAM allocation in megabytes.
	Memory int `yaml:"memory"`
}

// Template represents a VM template definition.
// Templates provide pre-configured VM setups for common use cases.
type Template struct {
	// Name is the unique identifier for the template.
	Name string `yaml:"name"`

	// Category is the template category (base, runtimes, ai-providers, zellij-layouts).
	Category string `yaml:"category"`

	// Description provides a human-readable explanation of the template.
	Description string `yaml:"description"`

	// Requirements lists system requirements for the template.
	Requirements []string `yaml:"requirements,omitempty"`

	// Base specifies the NixOS base configuration.
	Base string `yaml:"base"`

	// Runtimes lists the development runtimes included in the template.
	Runtimes []string `yaml:"runtimes,omitempty"`

	// Variables defines template-specific variables that can be customized.
	Variables map[string]string `yaml:"variables,omitempty"`
}

// VMStatus represents the current state of a VM.
type VMStatus string

const (
	// StatusStopped indicates the VM is not running.
	StatusStopped VMStatus = "stopped"

	// StatusRunning indicates the VM is currently running.
	StatusRunning VMStatus = "running"

	// StatusBuilding indicates the VM is being built.
	StatusBuilding VMStatus = "building"

	// StatusError indicates the VM is in an error state.
	StatusError VMStatus = "error"
)

// VMInfo contains runtime information about a VM.
type VMInfo struct {
	// Config is the VM's configuration.
	Config VMConfig

	// Status is the current state of the VM.
	Status VMStatus

	// PID is the process ID of the running VM (0 if stopped).
	PID int

	// Uptime is how long the VM has been running.
	Uptime time.Duration
}

// Runtime represents a development runtime option.
type Runtime struct {
	// Name is the runtime identifier (e.g., "python311").
	Name string `yaml:"name"`

	// Description is a human-readable description.
	Description string `yaml:"description"`

	// Packages lists the Nix packages to install.
	Packages []string `yaml:"packages"`
}

// AIProviderConfig represents configuration for an AI provider.
type AIProviderConfig struct {
	// Name is the provider identifier.
	Name string `yaml:"name"`

	// Model is the specific model to use.
	Model string `yaml:"model"`

	// APIKeyPath is the path to the API key file.
	APIKeyPath string `yaml:"api_key_path"`
}

// ShareConfig represents a shared directory between host and VM.
type ShareConfig struct {
	// Source is the host path to share.
	Source string `yaml:"source"`

	// MountPoint is the VM path where the share is mounted.
	MountPoint string `yaml:"mount_point"`

	// Tag is the virtiofs tag for the share.
	Tag string `yaml:"tag"`

	// Proto is the protocol to use (e.g., "virtiofs").
	Proto string `yaml:"proto"`

	// ReadOnly specifies whether the share is read-only.
	ReadOnly bool `yaml:"read_only,omitempty"`
}

// ClaudeShareConfig represents Claude configuration to be shared with the VM.
type ClaudeShareConfig struct {
	// Template is the name of the Claude config template to use.
	Template string `yaml:"template,omitempty"`

	// Source is the explicit path to a Claude config directory.
	Source string `yaml:"source,omitempty"`

	// Mode is the sharing mode: "copy" (isolated) or "mount" (shared).
	// Default is "copy" - creates an isolated copy in the VM.
	// "mount" directly shares the host path without isolation.
	Mode string `yaml:"mode,omitempty"`

	// OriginalSource is the original source path for reference (used for persistence).
	OriginalSource string `yaml:"original_source,omitempty"`
}

// ClaudeConfigTemplate represents a Claude configuration template.
type ClaudeConfigTemplate struct {
	// Name is the unique identifier for the template.
	Name string `yaml:"name"`

	// Description provides a human-readable explanation of the template.
	Description string `yaml:"description"`

	// SourcePath is the host path to the Claude config directory.
	SourcePath string `yaml:"source_path"`
}
