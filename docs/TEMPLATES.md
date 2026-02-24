# Template Development Guide

This guide covers the vmdev template system, including template structure, creating new templates, and best practices.

## Overview

Templates in vmdev provide pre-configured VM setups that can be composed to create custom development environments. They follow a composable pattern where base configurations, runtimes, AI providers, and terminal layouts can be combined.

## Template System Architecture

### Directory Structure

```
~/.vmdev/templates/
├── base/              # Base NixOS configurations
│   ├── nixos/
│   └── minimal/
├── runtimes/          # Development environments
│   ├── python311/
│   ├── nodejs20/
│   ├── go/
│   └── rust/
├── ai-providers/      # AI assistant integrations
│   ├── claude-sonnet/
│   └── gpt-4/
└── zellij-layouts/    # Terminal multiplexer layouts
    └── default/
```

Each template is a directory containing:
- `template.yaml` - Template metadata (required)
- `README.md` - Documentation (optional)
- Additional Nix files (optional)

### Template Categories

| Category | Purpose | Example Templates |
|----------|---------|------------------|
| `base` | Base NixOS configuration | `nixos`, `minimal` |
| `runtimes` | Development environments | `python311`, `nodejs20`, `go`, `rust` |
| `ai-providers` | AI assistant integration | `claude-sonnet`, `gpt-4` |
| `zellij-layouts` | Terminal layouts | `default`,` `split |

## Template Metadata

Each template must have a `template.yaml` file with the following structure:

```yaml
description: "Template description shown to users"
requirements:
  - "List of system requirements (e.g., minimum memory)"
variables:
  - name: "variable_name"
    description: "What this variable controls"
    default: "default_value"
    type: "string"  # string, number, boolean
```

### Example Template Metadata

```yaml
# ~/.vmdev/templates/runtimes/python311/template.yaml
description: "Python 3.11 development environment with common packages"
requirements:
  - "At least 2GB of RAM"
variables:
  - name: "pythonVersion"
    description: "Python version to install"
    default: "3.11"
    type: "string"
  - name: "installPipPackages"
    description: "Comma-separated list of pip packages to install"
    default: "numpy,pandas"
    type: "string"
```

## Creating a New Template

### Step 1: Create Template Directory

Create a directory under the appropriate category:

```bash
mkdir -p ~/.vmdev/templates/runtimes/my-custom-runtime
```

### Step 2: Create Template Metadata

Create `template.yaml`:

```yaml
description: "My custom development runtime"
requirements:
  - "Nix must be installed"
variables: []
```

### Step 3: Add Documentation (Optional)

Create `README.md`:

```markdown
# My Custom Runtime

This template provides a custom development environment.

## Features

- Feature 1
- Feature 2

## Usage

This template is automatically included when you specify the runtime.
```

### Step 4: Add Nix Configuration (Optional)

For more complex templates, add Nix configuration files:

```nix
# ~/.vmdev/templates/runtimes/my-custom-runtime/default.nix
{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    my-custom-package
  ];
}
```

## Template Composition

When creating a VM, templates are composed in a specific order:

1. **Base** - NixOS configuration
2. **Runtimes** - Development environments
3. **AI Provider** - AI assistant integration
4. **Zellij Layout** - Terminal setup

### Example Composition

```bash
vmdev create devvm --runtime python311,nodejs20 --ai claude-sonnet
```

This creates a VM with:
- Base NixOS configuration
- Python 3.11 runtime
- Node.js 20 runtime
- Claude Code integration

## Template Variables

Templates can define variables that users can customize:

### Defining Variables

```yaml
# template.yaml
variables:
  - name: "memoryLimit"
    description: "Maximum memory for this service"
    default: "2048"
    type: "number"
```

### Using Variables

Variables are passed to templates at VM creation time:

```go
// internal/vm/vm.go
type configData struct {
    Name       string
    VCPUs      int
    Memory     int
    Runtimes   []string
    AIProvider string
    // Variables from template
    TemplateVars map[string]string
}
```

## Template Best Practices

### 1. Keep Templates Focused

Each template should do one thing well. Prefer multiple small templates over one large template.

**Good**:
```
runtimes/python311/
runtimes/nodejs20/
```

**Avoid**:
```
runtimes/python-nodejs-rust-go/  # Too broad
```

### 2. Document Requirements

Always specify requirements in `template.yaml`:

```yaml
requirements:
  - "At least 4GB of RAM for compilation"
  - "Nix with flakes enabled"
```

### 3. Use Descriptive Names

Template names should clearly indicate their purpose:

```bash
# Good
runtimes/python311
ai-providers/claude-code

# Avoid
runtimes/py
ai-providers/ai
```

### 4. Provide Default Values

Always provide sensible defaults for variables:

```yaml
variables:
  - name: "packageCount"
    description: "Number of packages to install"
    default: "10"
    type: "number"
```

### 5. Test Templates

Test templates by creating a test VM:

```bash
# Create test VM with template
vmdev create testvm --runtime your-new-template

# Verify it works
vmdev start testvm
vmdev ssh testvm

# Clean up
vmdev delete testvm --force
```

### 6. Follow NixOS Conventions

Use proper NixOS module syntax:

```nix
{ config, pkgs, lib, ... }:

{
  # Use lib options for consistency
  options = {
    enableMyFeature = lib.mkEnableOption "my feature";
  };

  config = lib.mkIf config.enableMyFeature {
    environment.systemPackages = with pkgs; [
      my-package
    ];
  };
}
```

## Template API Reference

### Manager Methods

```go
// Create a template manager
manager := template.NewManager("/path/to/templates")

// Discover all templates
templates, err := manager.Discover()

// Discover by category
baseTemplates, err := manager.DiscoverByCategory(template.CategoryBase)

// Load specific template
tmpl, err := manager.Load("runtimes/python311")

// Compose template references for a VM config
refs, err := manager.Compose(vmConfig)
```

### Template Struct

```go
type Template struct {
    Name        string            // Template name
    Category    string            // Template category
    Description string            // Human-readable description
    Requirements []string        // System requirements
    Base        string           // NixOS base configuration
    Runtimes    []string         // Included runtimes
    Variables   map[string]string // Template variables
}
```

### TemplateRef Struct

```go
type TemplateRef struct {
    Path        string            // Flake reference path
    Category    TemplateCategory // Category enum
    Description string           // Description for display
}
```

## Built-in Templates

### Base Templates

| Template | Description |
|----------|-------------|
| `nixos` | Standard NixOS configuration |
| `minimal` | Minimal NixOS with just basics |

### Runtime Templates

| Template | Description |
|----------|-------------|
| `python311` | Python 3.11 with pip |
| `python312` | Python 3.12 with pip |
| `nodejs18` | Node.js 18 LTS |
| `nodejs20` | Node.js 20 LTS |
| `go` | Go programming language |
| `rust` | Rust toolchain |
| `ruby` | Ruby with Bundler |
| `java` | Java Development Kit |

### AI Provider Templates

| Template | Description |
|----------|-------------|
| `claude-sonnet` | Claude Code configuration |
| `gpt-4` | OpenAI GPT-4 integration |

### Zellij Layout Templates

| Template | Description |
|----------|-------------|
| `default` | Default Zellij layout |
| `split` | Split-pane layout |

## Troubleshooting

### Template Not Found

```
Error: Template "my-template" not found
```

**Solution**: Ensure the template directory exists under the correct category:
```bash
ls ~/.vmdev/templates/runtimes/my-template/
```

### Template Invalid

```
Error: template "my-template" is not a directory
```

**Solution**: Templates must be directories. Ensure you didn't create a file.

### Variables Not Applied

Variables must be defined in `template.yaml` and passed at VM creation time. Check that:
1. Variables are defined in `template.yaml`
2. VM is created with correct flags/options

## Contributing Templates

To contribute templates to the vmdev project:

1. Fork the repository
2. Add template directories under internal template paths
3. Add tests for template loading
4. Submit a pull request

See [CONTRIBUTING.md](CONTRIBUTING.md) for more details.
