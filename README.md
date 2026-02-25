# vmdev - Firecracker VM Management CLI

A command-line tool for managing Firecracker microVMs with template support and credential injection.

## Installation

```bash
# Clone and build
git clone https://github.com/yourusername/vmdev.git
cd vmdev
go build -o vmdev .

# Install to PATH
sudo mv vmdev /usr/local/bin/

# Or add to your PATH
export PATH=$PATH:/path/to/vmdev
```

## Quick Start

```bash
# Create a VM
vmdev create myvm

# Start the VM
vmdev start myvm

# SSH into the VM
vmdev ssh myvm

# Stop the VM
vmdev stop myvm

# List all VMs
vmdev list

# Delete a VM
vmdev delete myvm
```

## Commands

### VM Management

| Command | Description |
|---------|-------------|
| `vmdev create [name]` | Create a new VM |
| `vmdev start [name]` | Start a VM |
| `vmdev stop [name]` | Stop a running VM |
| `vmdev delete [name]` | Delete a VM |
| `vmdev list` | List all VMs |
| `vmdev info [name]` | Show VM details |
| `vmdev ssh [name]` | SSH into a VM |

### Template Management

| Command | Description |
|---------|-------------|
| `vmdev template list` | List all templates |
| `vmdev template show [name]` | Show template details |
| `vmdev template create [name]` | Create a template from ~/.claude/ |
| `vmdev template delete [name]` | Delete a template |

### Configuration Sync

| Command | Description |
|---------|-------------|
| `vmdev publish [name]` | Sync VM's .claude/ to template |
| `vmdev stop --save [name]` | Stop and save .claude/ to template |

## Configuration

### Templates

Templates are stored in `~/vmdev/templates/`. Each template is a directory containing:
- `template.json` - Template configuration
- `.claude/` - Claude configuration files (optional)

### Credentials

Credentials are stored securely in `~/vmdev/credentials/` with 0600 permissions:
- `anthropic` - Anthropic API key
- `openai` - OpenAI API key
- `github` - GitHub token
- `aws_access_key` - AWS access key
- `aws_secret_key` - AWS secret key

### VM Credentials

Each VM can be configured to inject specific credentials. Edit `vms/<name>/config.json`:

```json
{
  "credentials": {
    "anthropic_api_key": true,
    "openai_api_key": false,
    "github_token": false,
    "aws": false
  }
}
```

## Shell Completions

```bash
# Bash
source <(vmdev completion bash)

# Zsh
echo "autoload -U compinit; compinit" >> ~/.zshrc
vmdev completion zsh > "${fpath[1]}/_vmdev"

# Fish
vmdev completion fish | source
```

## Options

| Flag | Description |
|------|-------------|
| `-v, --verbose` | Verbose output |
| `-q, --quiet` | Quiet output (errors only) |
| `--config` | Config file (default: `~/.vmdev.yaml`) |

## Requirements

- Firecracker binary installed
- Root/sudo access for networking
- SSH access to VMs
