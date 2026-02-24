# vmdev

[![Build Status](https://github.com/maeste/vmdev/actions/workflows/build.yml/badge.svg)](https://github.com/maeste/vmdev/actions)
[![Go Version](https://img.shields.io/github/go-mod/go-version/maeste/vmdev)](https://github.com/maeste/vmdev)
[![License](https://img.shields.io/github/license/maeste/vmdev)](LICENSE)

vmdev is a CLI tool to manage NixOS microVMs for sandboxed AI development environments. It provides a streamlined workflow for creating and managing isolated development environments with composable templates, shared project directories, and terminal multiplexer integration.

## Key Features

- **Composable Templates**: Choose from base NixOS configurations, language runtimes (Python, Node.js, Go, Rust), AI provider integrations (Claude, OpenAI, Ollama), and Zellij terminal layouts
- **Isolated Development Environments**: Each VM is fully isolated with its own configuration, ensuring clean and reproducible development setups
- **Shared Projects Directory**: Projects directory mounted across all VMs for easy file sharing between host and VMs
- **Zellij Integration**: Built-in terminal multiplexer support for session persistence and pane management
- **Interactive Creation Wizard**: Guided VM creation with sensible defaults and helpful prompts
- **Nix-Powered**: Leverages NixOS for declarative configuration and reproducible system states

## Prerequisites

Before using vmdev, ensure you have the following installed:

- **Go 1.21+**: [Download Go](https://go.dev/dl/)
- **Nix 2.10+**: Install via [nix-installer](https://github.com/DeterminateSystems/nix-installer) or your distribution's package manager
- **KVM/QEMU**: Required for running microVMs. Enable in BIOS/UEFI or verify with:
  ```bash
  ls /dev/kvm
  ```
- **Additional Tools**: git, ssh, sudo

Run `vmdev doctor` to verify your system meets all requirements.

## Installation

### Option 1: Go Install

```bash
go install github.com/maeste/vmdev@latest
```

### Option 2: Binary Download

Download the latest binary for your platform from the [releases page](https://github.com/maeste/vmdev/releases):

```bash
# Linux (x86_64)
curl -L -o vmdev https://github.com/maeste/vmdev/releases/latest/download/vmdev-linux-amd64
chmod +x vmdev
sudo mv vmdev /usr/local/bin/
```

### Option 3: Build from Source

```bash
git clone https://github.com/maeste/vmdev.git
cd vmdev
make build
```

The binary will be created as `./vmdev` in the project directory. You can also run `make install` to install it to `$GOPATH/bin`.

## Quick Start

### 1. Verify System Requirements

```bash
vmdev doctor
```

This checks Nix installation, KVM availability, required tools, and disk space.

### 2. Create a VM

Create a new development VM with Python and Node.js runtimes:

```bash
vmdev create dev --runtime python311,nodejs20
```

Or use interactive mode for guided creation:

```bash
vmdev create -i
```

### 3. Start the VM

```bash
vmdev start dev
```

### 4. SSH into the VM

```bash
vmdev ssh dev
```

### 5. Stop the VM

```bash
vmdev stop dev
```

## Command Reference

| Command | Description |
|---------|-------------|
| [`vmdev create <name>`](#create-command) | Create a new VM |
| [`vmdev start <name>`](#start-command) | Start a VM |
| [`vmdev stop <name>`](#stop-command) | Stop a running VM |
| [`vmdev delete <name>`](#delete-command) | Delete a VM |
| [`vmdev list`](#list-command) | List all VMs |
| [`vmdev info <name>`](#info-command) | Show VM details |
| [`vmdev ssh <name>`](#ssh-command) | SSH into a VM |
| [`vmdev update <name>`](#update-command) | Update VM packages |
| [`vmdev rebuild <name>`](#rebuild-command) | Rebuild VM from scratch |
| [`vmdev template list`](#template-list-command) | List available templates |
| [`vmdev template show <name>`](#template-show-command) | Show template details |
| [`vmdev doctor`](#doctor-command) | Check system requirements |

### Create Command

Create a new microVM with specified configuration.

```bash
vmdev create <name> [flags]
```

**Flags:**
- `--runtime` - Comma-separated list of runtimes (e.g., `python311,nodejs20`)
- `--ai` - AI provider (e.g., `claude-sonnet`, `gpt-4`)
- `--vcpu` - Number of virtual CPUs (default: 4)
- `--memory` - RAM in MB (default: 4096)
- `-i, --interactive` - Run in interactive mode

**Examples:**
```bash
vmdev create myvm
vmdev create dev --runtime python311,nodejs20 --vcpu 8 --memory 8192
vmdev create ai --ai claude-sonnet
vmdev create --interactive
```

### Start Command

Start an existing microVM.

```bash
vmdev start <name>
```

**Example:**
```bash
vmdev start dev
```

### Stop Command

Stop a running microVM.

```bash
vmdev stop <name> [flags]
```

**Flags:**
- `--force` - Force stop the VM

**Example:**
```bash
vmdev stop dev
vmdev stop dev --force
```

### Delete Command

Delete a microVM and its configuration.

```bash
vmdev delete <name> [flags]
```

**Flags:**
- `--force` - Force delete without confirmation

**Example:**
```bash
vmdev delete dev --force
```

### List Command

List all existing microVMs.

```bash
vmdev list [flags]
```

**Flags:**
- `--running` - Show only running VMs
- `--json` - Output as JSON

**Examples:**
```bash
vmdev list
vmdev list --running
vmdev list --json
```

### Info Command

Display detailed information about a specific VM.

```bash
vmdev info <name> [flags]
```

**Flags:**
- `--export` - Export config as YAML

**Examples:**
```bash
vmdev info dev
vmdev info dev --export
```

### SSH Command

Open an SSH connection to a running microVM.

```bash
vmdev ssh <name>
```

**Example:**
```bash
vmdev ssh dev
```

### Update Command

Update packages in a VM without rebuilding.

```bash
vmdev update <name> [flags]
```

**Flags:**
- `--rollback` - Rollback to previous generation if update fails

**Examples:**
```bash
vmdev update dev
vmdev update dev --rollback
```

### Rebuild Command

Rebuild a VM from scratch while preserving user data in `~/projects`.

```bash
vmdev rebuild <name>
```

**Example:**
```bash
vmdev rebuild dev
```

### Template List Command

List all available VM templates.

```bash
vmdev template list [flags]
```

**Flags:**
- `--type` - Filter by category (base, runtimes, ai-providers, zellij-layouts)

**Examples:**
```bash
vmdev template list
vmdev template list --type runtimes
vmdev template list --type ai-providers
```

### Template Show Command

Show detailed information about a specific template.

```bash
vmdev template show <name>
```

**Example:**
```bash
vmdev template show nixos
vmdev template show python311
```

### Doctor Command

Run diagnostics to verify system requirements.

```bash
vmdev doctor
```

Checks include:
- Nix installation and version (>=2.10)
- KVM availability (/dev/kvm)
- Required tools (git, ssh, zellij)
- Templates directory
- Config file validity
- Available disk space (>10GB)

## Configuration

### Global Config

vmdev uses a global configuration file at `~/.vmdev/config.yaml`. If not present, default values are used.

**Default Paths:**
- `~/.vmdev/vms/` - VM configurations
- `~/.vmdev/templates/` - Template directory
- `~/.vmdev/secrets/` - Encrypted secrets
- `~/projects/` - Shared projects directory

**Example Configuration:**

```yaml
version: "1.0"

paths:
  projects: ~/projects
  templates: ~/.vmdev/templates
  vms: ~/.vmdev/vms
  secrets: ~/.vmdev/secrets

defaults:
  base_template: nixos
  vcpu: 4
  memory: 4096
```

### Per-VM Configuration

Each VM has its own configuration stored at `~/.vmdev/vms/<name>/vm.yaml`:

```yaml
name: dev
base: nixos
runtimes:
  - python311
  - nodejs20
ai_provider: claude-sonnet
vcpus: 4
memory: 4096
ssh_port: 2222
created: "2024-01-15T10:30:00Z"
```

## Project Structure

```
vmdev/
├── cmd/                 # CLI commands
│   ├── root.go          # Root command and global flags
│   ├── vm.go            # VM lifecycle commands
│   ├── template.go      # Template management
│   └── diag.go          # Diagnostic commands
├── internal/            # Core business logic
│   ├── config/         # Configuration management
│   ├── vm/              # VM operations
│   ├── template/        # Template discovery
│   ├── nix/             # Nix utilities
│   └── ...
├── pkg/types/           # Shared type definitions
├── main.go              # Entry point
├── Makefile             # Build targets
└── README.md            # This file
```

## Development

### Build and Test

```bash
# Build the binary
make build

# Run tests
make test

# Build and run
make run

# Clean build artifacts
make clean

# Run linter
make lint

# Format code
make fmt
```

### Available Make Targets

| Target | Description |
|--------|-------------|
| `make build` | Build the binary |
| `make test` | Run tests |
| `make run` | Build and run |
| `make clean` | Clean build artifacts |
| `make lint` | Run linter (requires golangci-lint) |
| `make fmt` | Format code |
| `make tidy` | Tidy go modules |
| `make install` | Install binary to GOPATH/bin |

## Contributing

Contributions are welcome! Please read our [contributing guidelines](CONTRIBUTING.md) before submitting pull requests.

## License

This project is licensed under the terms included in the [LICENSE](LICENSE) file.
