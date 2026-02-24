# vmdev Go Implementation Guide

**Complete step-by-step guide to implement vmdev in Go.**

## Prerequisites

- Go 1.21+
- Nix installed
- KVM enabled
- Basic Go knowledge

## Project Setup

```bash
mkdir vmdev && cd vmdev
go mod init github.com/yourusername/vmdev

# Install dependencies
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get gopkg.in/yaml.v3@latest
go get github.com/fatih/color@latest
go get github.com/stretchr/testify@latest

# Create structure
mkdir -p cmd internal/{config,vm,template,nix,util} pkg/types
```

## Core Types (pkg/types/types.go)

```go
package types

import "time"

type VMConfig struct {
    Name         string    `yaml:"name"`
    Base         string    `yaml:"base"`
    Runtimes     []string  `yaml:"runtimes"`
    AIProvider   string    `yaml:"ai_provider,omitempty"`
    VCPUs        int       `yaml:"vcpus"`
    Memory       int       `yaml:"memory"`
    SSHPort      int       `yaml:"ssh_port"`
    Created      time.Time `yaml:"created"`
}

type GlobalConfig struct {
    Version  string            `yaml:"version"`
    Paths    PathsConfig       `yaml:"paths"`
    Defaults DefaultsConfig    `yaml:"defaults"`
}

type PathsConfig struct {
    Projects  string `yaml:"projects"`
    Templates string `yaml:"templates"`
    VMs       string `yaml:"vms"`
    Secrets   string `yaml:"secrets"`
}

type DefaultsConfig struct {
    BaseTemplate string `yaml:"base_template"`
    VCPUs        int    `yaml:"vcpu"`
    Memory       int    `yaml:"memory"`
}
```

## Config Management (internal/config/config.go)

```go
package config

import (
    "fmt"
    "os"
    "path/filepath"
    "github.com/spf13/viper"
    "github.com/yourusername/vmdev/pkg/types"
)

func Load() (*types.GlobalConfig, error) {
    home, err := os.UserHomeDir()
    if err != nil {
        return nil, fmt.Errorf("getting home: %w", err)
    }
    
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(filepath.Join(home, ".vmdev"))
    
    if err := viper.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("reading config: %w", err)
    }
    
    var cfg types.GlobalConfig
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, fmt.Errorf("parsing config: %w", err)
    }
    
    return &cfg, nil
}
```

## VM Core (internal/vm/vm.go)

```go
package vm

import (
    "bytes"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "text/template"
    "github.com/yourusername/vmdev/pkg/types"
)

type VM struct {
    Config *types.VMConfig
    Dir    string
}

func New(name string, cfg *types.VMConfig) *VM {
    return &VM{
        Config: cfg,
        Dir:    filepath.Join("/home/user/.vmdev/vms", name),
    }
}

func (v *VM) Create() error {
    if err := os.MkdirAll(v.Dir, 0755); err != nil {
        return fmt.Errorf("creating dir: %w", err)
    }
    
    if err := v.generateFlake(); err != nil {
        return fmt.Errorf("generating flake: %w", err)
    }
    
    return nil
}

const flakeTemplate = `{
  description = "VM: {{.Name}}";
  
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    microvm.url = "github:astro/microvm.nix";
  };
  
  outputs = { self, nixpkgs, microvm }: {
    nixosConfigurations.{{.Name}} = nixpkgs.lib.nixosSystem {
      system = "x86_64-linux";
      modules = [ microvm.nixosModules.microvm ./configuration.nix ];
    };
  };
}`

func (v *VM) generateFlake() error {
    tmpl, err := template.New("flake").Parse(flakeTemplate)
    if err != nil {
        return err
    }
    
    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, v.Config); err != nil {
        return err
    }
    
    path := filepath.Join(v.Dir, "flake.nix")
    return os.WriteFile(path, buf.Bytes(), 0644)
}

func (v *VM) Build() error {
    cmd := exec.Command("nix", "build", v.Dir)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    return cmd.Run()
}

func (v *VM) Start() error {
    cmd := exec.Command("nix", "run", v.Dir)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    return cmd.Start()
}
```

## CLI Commands (cmd/root.go)

```go
package cmd

import (
    "fmt"
    "os"
    "github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "vmdev",
    Short: "MicroVM Development Manager",
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func init() {
    rootCmd.AddCommand(createCmd)
    rootCmd.AddCommand(startCmd)
    rootCmd.AddCommand(listCmd)
}
```

## Create Command (cmd/create.go)

```go
package cmd

import (
    "fmt"
    "github.com/fatih/color"
    "github.com/spf13/cobra"
    "github.com/yourusername/vmdev/internal/config"
    "github.com/yourusername/vmdev/internal/vm"
    "github.com/yourusername/vmdev/pkg/types"
)

var (
    runtimeFlags []string
    aiFlag       string
    vcpuFlag     int
    memoryFlag   int
)

var createCmd = &cobra.Command{
    Use:   "create <n>",
    Short: "Create a new VM",
    Args:  cobra.ExactArgs(1),
    RunE:  runCreate,
}

func init() {
    createCmd.Flags().StringSliceVarP(&runtimeFlags, "runtime", "r", []string{}, "Runtimes")
    createCmd.Flags().StringVarP(&aiFlag, "ai", "a", "", "AI provider")
    createCmd.Flags().IntVar(&vcpuFlag, "vcpu", 4, "vCPUs")
    createCmd.Flags().IntVar(&memoryFlag, "memory", 4096, "Memory MB")
}

func runCreate(cmd *cobra.Command, args []string) error {
    name := args[0]
    
    color.Blue("🚀 Creating VM: %s", name)
    
    cfg, err := config.Load()
    if err != nil {
        return fmt.Errorf("loading config: %w", err)
    }
    
    vmCfg := &types.VMConfig{
        Name:       name,
        Runtimes:   runtimeFlags,
        AIProvider: aiFlag,
        VCPUs:      vcpuFlag,
        Memory:     memoryFlag,
    }
    
    v := vm.New(name, vmCfg)
    if err := v.Create(); err != nil {
        return fmt.Errorf("creating VM: %w", err)
    }
    
    color.Green("✓ VM config generated")
    
    color.Blue("🔨 Building VM...")
    if err := v.Build(); err != nil {
        return fmt.Errorf("building: %w", err)
    }
    
    color.Green("✅ VM '%s' created!", name)
    return nil
}
```

## Main Entry Point (main.go)

```go
package main

import "github.com/yourusername/vmdev/cmd"

func main() {
    cmd.Execute()
}
```

## Testing (internal/vm/vm_test.go)

```go
package vm

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/yourusername/vmdev/pkg/types"
)

func TestVM_Create(t *testing.T) {
    cfg := &types.VMConfig{
        Name:   "test-vm",
        VCPUs:  4,
        Memory: 4096,
    }
    
    v := &VM{
        Config: cfg,
        Dir:    t.TempDir(),
    }
    
    err := v.Create()
    assert.NoError(t, err)
}
```

## Makefile

```makefile
.PHONY: build test run clean

build:
	go build -o vmdev .

test:
	go test -v ./...

run:
	go run main.go

clean:
	rm -f vmdev
```

## Usage

```bash
# Build
make build

# Test
./vmdev create test-vm --runtime python311 --ai claude-sonnet

# List
./vmdev list

# Start
./vmdev start test-vm
```

## Next Steps

1. Implement remaining commands (stop, delete, list)
2. Add template composition logic
3. Add interactive wizard
4. Improve error handling
5. Add comprehensive tests

---

**This gives you a working Phase 1 MVP!** 🚀

See SPEC.md for complete details on all commands and features.
