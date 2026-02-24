# Architecture Documentation

This document provides an overview of the vmdev system architecture, including package organization, data flow, and design decisions.

## Overview

vmdev is a CLI tool for managing NixOS-based microVMs for isolated development environments. It generates NixOS configurations and manages the VM lifecycle through a simple command-line interface.

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         CLI Layer                           │
│                      (cmd/root.go)                          │
│  - create, start, stop, delete, list, info, ssh           │
│  - template commands                                        │
│  - diagnostic commands                                      │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Business Logic Layer                     │
│                     (internal/*)                             │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐ │
│  │  config  │ │    vm    │ │ template │ │    wizard    │ │
│  └──────────┘ └──────────┘ └──────────┘ └──────────────┘ │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐ │
│  │   nix    │ │  output  │ │ progress │ │   errors     │ │
│  └──────────┘ └──────────┘ └──────────┘ └──────────────┘ │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      Types Layer                            │
│                    (pkg/types/types.go)                     │
│  - VMConfig, GlobalConfig, Template                        │
│  - VMStatus, Runtime, AIProviderConfig                    │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                   External Systems                          │
│  - Nix/NixOS (flake.nix, configuration.nix generation)    │
│  - QEMU/KVM (microvm.nix hypervisor)                      │
│  - SSH (VM access)                                         │
│  - File System (VM configs stored in ~/.vmdev/)            │
└─────────────────────────────────────────────────────────────┘
```

## Package Overview

### cmd/ - CLI Commands

The command layer using [Cobra](https://github.com/spf13/cobra) for CLI framework.

| File | Purpose |
|------|---------|
| `root.go` | Root command, global flags, version |
| `vm.go` | VM lifecycle commands (create, start, stop, delete, list, info, ssh, update, rebuild) |
| `template.go` | Template management commands |
| `diag.go` | Diagnostic commands (doctor, logs) |

**Key Commands:**
- `vmdev create` - Create a new microVM
- `vmdev start` - Start a VM
- `vmdev stop` - Stop a running VM
- `vmdev delete` - Delete a VM
- `vmdev list` - List all VMs
- `vmdev info` - Show VM details
- `vmdev ssh` - SSH into a VM
- `vmdev update` - Update packages in a VM
- `vmdev rebuild` - Rebuild a VM from scratch
- `vmdev template list` - List available templates
- `vmdev doctor` - Run diagnostic checks

### internal/config/ - Configuration Management

Handles loading and saving global configuration using [Viper](https://github.com/spf13/viper).

**Key Functions:**
- `Load()` - Load global config from `~/.vmdev/config.yaml`
- `Save()` - Save global config to disk
- `Validate()` - Validate configuration values
- `defaultConfig()` - Return default configuration

**Default Paths:**
- Projects: `~/projects`
- Templates: `~/.vmdev/templates`
- VMs: `~/.vmdev/vms`
- Secrets: `~/.vmdev/secrets`

### internal/vm/ - VM Operations

Core VM lifecycle management.

**Key Types:**
- `VM` - Represents a virtual machine instance
- `Config` - Alias for types.VMConfig

**Key Methods:**
- `New(cfg, globalCfg)` - Create VM instance
- `Get(globalCfg, name)` - Load existing VM
- `List(globalCfg)` - List all VMs
- `Create()` - Create VM (generate configs, build)
- `Start()` - Start the VM
- `Stop(force)` - Stop the VM
- `SSH()` - Open SSH connection
- `Delete()` - Delete VM and configs
- `GenerateFlake()` - Generate flake.nix
- `GenerateConfig()` - Generate configuration.nix

### internal/template/ - Template System

Template discovery and composition.

**Key Types:**
- `Manager` - Template manager
- `TemplateCategory` - Category enum (base, runtimes, ai-providers, zellij-layouts)
- `TemplateRef` - Reference to a template
- `TemplateMetadata` - Template metadata from YAML
- `TemplateVariable` - Configurable variable

**Key Methods:**
- `Discover()` - Scan and return all templates
- `DiscoverByCategory(category)` - Filter by category
- `Load(name)` - Load specific template
- `Compose(config)` - Generate template references for a VM

### internal/errors/ - Error Handling

Custom error types with suggestions for users.

**Key Types:**
- `VMError` - Custom error with code, message, suggestion
- `ErrorCode` - Error category enum

**Error Codes:**
- `ErrCodeVMNotFound` - VM not found
- `ErrCodeVMExists` - VM already exists
- `ErrCodeConfigInvalid` - Invalid configuration
- `ErrCodeNixNotFound` - Nix not installed
- And many more...

### internal/output/ - Output Formatting

Consistent CLI output with colors and formatting.

**Key Functions:**
- `Infof()` - Print info message
- `Successf()` - Print success message
- `Warning()` - Print warning
- `Error()` - Print error
- `Highlight()` - Highlight text (bold/colored)

### internal/progress/ - Progress Indicators

Spinners and progress tracking.

**Key Types:**
- `Spinner` - ASCII spinner for long operations

### internal/wizard/ - Interactive Creation

Interactive VM creation wizard using [survey](https://github.com/AlecAivazis/survey).

### internal/doctor/ - Diagnostics

Health checks for the development environment.

### pkg/types/ - Shared Types

Core data structures used throughout the application.

**Key Types:**

```go
// VMConfig - Per-VM configuration
type VMConfig struct {
    Name       string    // VM name
    Base       string    // Base NixOS template
    Runtimes   []string  // Development runtimes
    AIProvider string    // AI assistant integration
    VCPUs      int       // Virtual CPUs
    Memory     int       // RAM in MB
    SSHPort    int       // Host port for SSH
    Created    time.Time // Creation timestamp
}

// GlobalConfig - Global settings
type GlobalConfig struct {
    Version string
    Paths   PathsConfig
    Defaults DefaultsConfig
}

// Template - VM template definition
type Template struct {
    Name        string
    Category    string
    Description string
    Requirements []string
    Base        string
    Runtimes    []string
    Variables   map[string]string
}

// VMStatus - Current VM state
type VMStatus string
const (
    StatusStopped  VMStatus = "stopped"
    StatusRunning VMStatus = "running"
    StatusBuilding VMStatus = "building"
    StatusError   VMStatus = "error"
)
```

## Data Flow

### VM Creation Flow

```
User runs: vmdev create myvm --runtime python311 --vcpu 4

1. Command Layer (cmd/vm.go)
   - Validates VM name
   - Parses flags (runtime, vcpu, memory)
   - Loads global config

2. VM Operations (internal/vm/vm.go)
   - Creates VM instance with config
   - Creates VM directory structure

3. Config Generation
   - GenerateFlake() → flake.nix
   - GenerateConfig() → configuration.nix

4. Save Configuration
   - SaveConfig() → vm.yaml

5. Build VM
   - Run nix build

6. Success output
```

### Configuration Loading Flow

```
1. User runs any vmdev command
2. config.Load() is called
3. Viper searches for config in order:
   - Current directory
   - ~/.vmdev/config.yaml
4. If not found, returns default config
5. Config is unmarshaled into GlobalConfig struct
6. Used by VM operations to locate VM directories
```

## Design Decisions

### 1. NixOS-Based VMs

**Decision**: Use NixOS for VM base system

**Rationale**:
- Reproducible configurations via Nix flakes
- Declarative system configuration
- Easy package management
- microvm.nix provides lightweight VM images

**Trade-offs**:
- Requires Nix to be installed on host
- Longer initial build times
- Learning curve for users unfamiliar with Nix

### 2. Template Composition

**Decision**: Composable templates instead of monolithic images

**Rationale**:
- Flexibility to combine runtimes
- Smaller base images
- Easier to customize
- Reusable across VMs

**Categories**:
- `base` - Base NixOS configurations
- `runtimes` - Development environments (Python, Node.js, Go, Rust)
- `ai-providers` - Claude Code, GPT integrations
- `zellij-layouts` - Terminal multiplexer layouts

### 3. YAML Configuration

**Decision**: Use YAML for all configuration files

**Rationale**:
- Human-readable and editable
- Well-supported in Go (gopkg.in/yaml.v3)
- NixOS uses Nix expressions, but YAML for user configs

**Trade-offs**:
- Less type-safe than Go structs at runtime
- No built-in validation

### 4. Custom Error Types

**Decision**: Custom error types with user-friendly suggestions

**Rationale**:
- CLI tools need actionable error messages
- Users may not understand technical errors
- Suggestion field provides next steps

### 5. Viper for Configuration

**Decision**: Use Viper for global config loading

**Rationale**:
- Handles multiple config formats
- Environment variable support
- Default values
- Well-integrated with Cobra

### 6. Template Pattern for Nix Generation

**Decision**: Use Go's text/template for generating Nix files

**Rationale**:
- Familiar to Go developers
- Separates template from logic
- Testable

**Example** (from internal/vm/vm.go):
```go
const configTemplate = `
{ config, pkgs, ... }:
{
  microvm = {
    memMiB = {{.Memory}};
    vcpu = {{.VCPUs}};
  };
  ...
}
`
```

## Extension Points

### Adding New Commands

1. Add command definition in appropriate file under `cmd/`
2. Register in `cmd/root.go` init()
3. Implement RunE function
4. Add tests in corresponding internal package

### Adding New Template Categories

1. Add category constant in `internal/template/template.go`
2. Update `Discover()` to include new category
3. Add template directory structure
4. Create template.yaml metadata files

### Adding New VM Operations

1. Add method to `VM` struct in `internal/vm/vm.go`
2. Add command in `cmd/vm.go` that calls the method
3. Add appropriate error handling
4. Add tests

## Security Considerations

- VM configurations stored in user home directory
- SSH access via key-based authentication (password disabled)
- No privileged operations without user consent
- Secrets path separated from general config
- Firewall disabled inside VMs (microVM isolation)

See [SECURITY.md](SECURITY.md) for detailed security model.
