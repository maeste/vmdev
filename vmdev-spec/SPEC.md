# 🎯 MicroVM Manager CLI - Complete Specification (Go Implementation)

**Project:** vmdev | **Version:** 1.0 | **Language:** Go 1.21+

## Executive Summary

CLI tool in **Go** to manage NixOS microVMs for isolated development environments.

### Why Go?

- ✅ **Best subprocess handling** (`os/exec` - used by Docker/Kubernetes)
- ✅ **Explicit error handling** (critical for system tools)
- ✅ **Single static binary** (5-10MB, zero dependencies)
- ✅ **Standard library** (templates, YAML, all built-in)
- ✅ **Industry standard** (kubectl, terraform, docker use Go)
- ✅ **Long-term stability** (Go 1 compatibility guarantee)

### Architecture

```
vmdev (Go binary) → Manages microVMs via Nix
├─ Templates (composable Nix modules)
├─ VMs (generated configs + state)
└─ Projects (shared folder R/W)
```

## Tech Stack

**Language:** Go 1.21+

**Core Dependencies:**
- `github.com/spf13/cobra` - CLI framework
- `github.com/spf13/viper` - Config management
- `gopkg.in/yaml.v3` - YAML parsing
- `text/template` - Template engine (stdlib)
- `os/exec` - Subprocess execution (stdlib)

**Project Structure:**
```
vmdev/
├── main.go
├── cmd/              # Cobra commands
│   ├── create.go
│   ├── start.go
│   └── ...
├── internal/         # Internal packages
│   ├── config/
│   ├── vm/
│   ├── template/
│   └── nix/
└── pkg/types/        # Shared types
```

## CLI Commands

### Core Commands
```bash
vmdev create <name> [--runtime python311,nodejs20] [--ai claude-sonnet]
vmdev start <name>
vmdev stop <name>
vmdev delete <name>
vmdev list
vmdev info <name>
vmdev ssh <name>
```

### Template Management
```bash
vmdev template list
vmdev template show <name>
```

### Diagnostics
```bash
vmdev doctor        # Check system requirements
vmdev logs <name>   # View VM logs
```

## Key Features

1. **Template Composition**
   - Base + Runtime(s) + AI Provider + Layout
   - Composable Nix modules
   - Easy to extend

2. **Isolation**
   - Separate Claude Code configs per VM
   - API keys isolated
   - Git push blocked from VMs

3. **Shared Projects**
   - `~/projects` mounted R/W in all VMs
   - Git commits in VM, push from host

4. **Zellij Integration**
   - Auto-start with custom layouts
   - 3-pane default (1 top + 2 bottom)

## Implementation Phases

**Phase 1 (MVP - 1-2 weeks):**
- CLI skeleton with Cobra
- Config loading (Viper)
- Template system
- create/start/stop/delete/list
- 2-3 templates of each type

**Phase 2 (Enhanced - 2-3 weeks):**
- Interactive wizard
- More templates
- Better UX (colors, progress bars)
- Template management commands

**Phase 3 (Advanced - 2-3 weeks):**
- rebuild/update commands
- Skills management
- Secrets encryption
- Diagnostics (doctor)

**Phase 4 (Polish - 1-2 weeks):**
- Performance optimization
- Documentation
- CI/CD
- Release automation

## Success Criteria

**Performance:**
- VM create: <30s (cached)
- VM start: <10s
- Binary size: <15MB
- Memory usage: <50MB

**Quality:**
- Test coverage >70%
- golangci-lint passes
- No race conditions
- Proper error messages

## Go Best Practices

**Error Handling:**
```go
if err := vm.Build(); err != nil {
    return fmt.Errorf("building VM %s: %w", vm.Name, err)
}
```

**Subprocess:**
```go
cmd := exec.Command("nix", "build", path)
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
if err := cmd.Run(); err != nil {
    return fmt.Errorf("nix build: %w", err)
}
```

**Templates:**
```go
tmpl := template.Must(template.Parse(flakeTemplate))
tmpl.Execute(writer, vmConfig)
```

## Security Model

- **Git push blocked**: URL rewriting + pre-push hook
- **API keys isolated**: Per-VM secrets, not in config
- **Sandboxed**: VMs cannot affect host
- **No remote access**: SSH only from localhost

## Documentation

See:
- `docs/QUICKSTART.md` - Implementation guide
- `docs/WORKFLOWS.md` - Usage examples
- `templates/` - Template examples
- `examples/` - Generated file examples

---

**Status:** Ready for Implementation
**Next:** Read QUICKSTART.md and start Phase 1

For complete details on CLI commands, template system, and workflows, 
this is a summary. Full specification includes:
- Detailed command syntax and examples
- Complete template structure
- Configuration file formats
- Error handling patterns
- Testing strategy
- Troubleshooting guide

**Ready to build!** 🚀
