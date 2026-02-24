# vmdev - MicroVM Development Manager (Go Implementation)

Complete specification and templates for building a Go CLI tool to manage NixOS microVMs.

## 📦 Contents

```
vmdev-spec/
├── SPEC.md                    # Complete specification (READ FIRST)
├── README.md                  # This file
├── templates/                 # Nix template examples
│   ├── base/dev-full.nix
│   ├── runtimes/{python311,nodejs20}.nix
│   ├── ai-providers/claude-sonnet.nix
│   └── zellij-layouts/{config,three-pane}.kdl
├── examples/                  # Generated file examples
│   ├── generated-flake.nix
│   └── generated-configuration.nix
└── docs/
    ├── QUICKSTART.md         # Go implementation guide ⭐
    └── WORKFLOWS.md          # Usage examples
```

## 🎯 What is vmdev?

**vmdev** is a Go CLI tool for managing isolated development environments as NixOS microVMs.

### Why Go?

- ✅ Perfect for subprocess-heavy tools (Docker/Kubernetes use it)
- ✅ Single 8MB binary, zero dependencies
- ✅ Explicit error handling (critical for system tools)
- ✅ Fast startup, low memory footprint
- ✅ Industry standard for CLI tools

### Key Features

- **Template-based**: Compose VMs from reusable templates
- **Isolated**: Each VM has separate configs, API keys, skills
- **Sandboxed**: Git push blocked, safe experimentation
- **Shared Projects**: All VMs access same `~/projects` folder
- **Fast**: <10s startup, uses microvm.nix
- **Multi-everything**: Multiple runtimes, AI providers per VM

## 🚀 Quick Example

Once implemented:

```bash
# Create Python VM with Claude Sonnet
vmdev create my-project --runtime python311 --ai claude-sonnet

# Start (opens Zellij with 3-pane layout)
vmdev start my-project

# Work in isolated environment...

# Stop
vmdev stop my-project
```

## 📖 For Developers

**Start here:**
1. Read `SPEC.md` - Understand architecture
2. Read `docs/QUICKSTART.md` - Step-by-step Go implementation ⭐
3. Study `templates/` - Learn template structure
4. Check `examples/` - See generated outputs
5. Start coding Phase 1!

**Tech Stack:**
- Go 1.21+
- Cobra (CLI)
- Viper (config)
- text/template (generation)
- os/exec (subprocess)

**Project Structure:**
```go
vmdev/
├── main.go
├── cmd/              // Cobra commands
├── internal/         // Core logic
│   ├── config/
│   ├── vm/
│   ├── template/
│   └── nix/
└── pkg/types/        // Shared types
```

## 📋 Implementation Phases

1. **Phase 1 (MVP)**: Basic create/start/stop, 2-3 templates
2. **Phase 2**: Interactive wizard, more templates, better UX
3. **Phase 3**: rebuild/update, skills, secrets, diagnostics
4. **Phase 4**: Polish, docs, CI/CD

## 🎨 Example VM Composition

```bash
vmdev create webapp \
  --runtime python312,nodejs20 \
  --ai claude-sonnet \
  --memory 6144

# Generates VM with:
# - Python 3.12 + Node 20
# - Claude Code with Anthropic
# - 6GB RAM
# - Zellij 3-pane layout
# - Shared ~/projects folder
```

## 🔗 Key Concepts

**Template Composition:**
```
VM = Base + Runtime(s) + AI Provider + Layout
```

**Isolation Model:**
- Per-VM: Claude configs, MCP servers, skills, API keys
- Shared: Projects folder, Git repos (committed code)

**Security:**
- Git push blocked from VMs
- API keys per-VM
- Sandboxed execution

## 📚 Documentation

- **SPEC.md**: Complete system specification
- **docs/QUICKSTART.md**: Go implementation guide (START HERE!)
- **docs/WORKFLOWS.md**: Real usage examples
- **templates/**: Nix template examples
- **examples/**: Generated file examples

## ✅ Next Steps

1. ✅ Review SPEC.md
2. ✅ Read docs/QUICKSTART.md
3. ⏳ Set up Go environment
4. ⏳ Implement Phase 1
5. ⏳ Test with real workflow

## 🚀 Quick Start

```bash
# Prerequisites
go version  # Needs 1.21+
nix --version
ls /dev/kvm  # KVM enabled

# Start implementing
cd vmdev-spec/docs
cat QUICKSTART.md  # Follow this guide!
```

---

**Version:** 1.0 (Go Implementation)
**Status:** Ready for Implementation
**Language:** Go 1.21+

Happy coding! 🎉
