# Development Guide

## Project Structure

```
vmdev/
├── main.go           # Entry point
├── cmd/              # CLI commands
│   ├── root.go       # Root command
│   └── version.go    # Version command
├── pkg/
│   ├── config/       # Configuration management
│   ├── firecracker/ # Firecracker integration
│   └── template/    # VM templates
├── assets/           # VM assets (kernel, rootfs)
├── scripts/          # Helper scripts
├── templates/        # VM template definitions
├── vms/              # VM state and data
└── docs/             # Documentation
```

## Building

```bash
# Build the binary
go build -o vmdev

# Install to PATH
go install

# Run tests
go test ./...
```

## Adding New Commands

1. Create a new file in `cmd/` (e.g., `cmd/start.go`)
2. Define the command using Cobra
3. Add it to root in `init()` or directly in the file

Example:
```go
package cmd

import (
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a VM",
	Run: func(cmd *cobra.Command, args []string) {
		// Implementation
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
```

## Dependencies

- **Cobra** - CLI framework
- **Viper** - Configuration management

## Configuration

vmdev looks for config in:
1. `--config` flag
2. `$HOME/.vmdev.yaml`
3. Environment variables (prefixed with `VMD_`)

## VM Storage

- VM definitions: `vms/` directory (JSON files)
- Templates: `templates/` directory
- Assets: `assets/kernel/`, `assets/rootfs/`
