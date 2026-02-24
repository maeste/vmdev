package cmd

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
	vmerrors "github.com/user/vmdev/internal/errors"
	"github.com/user/vmdev/internal/output"
	"github.com/user/vmdev/internal/progress"
)

var (
	// Version is set at build time.
	Version = "dev"

	// BuildTime is set at build time.
	BuildTime = "unknown"

	configPath string
	quiet      bool
)

var rootCmd = &cobra.Command{
	Use:   "vmdev",
	Short: "MicroVM Development Manager",
	Long: `vmdev is a CLI tool to manage NixOS microVMs for isolated development environments.

Create and manage development environments with:
  - Composable templates (base, runtimes, AI providers)
  - Isolated Claude Code configurations per VM
  - Shared projects directory mounted in all VMs
  - Zellij terminal multiplexer integration

Use "vmdev --help" for more information.`,
	Version: Version + "\nBuilt: " + BuildTime,
}

// PersistentFlags adds global flags available to all subcommands
func PersistentFlags(p *cobra.Command) {
	p.PersistentFlags().StringVar(&configPath, "config", "", "Path to config file (default ~/.vmdev/config.yaml)")
	p.PersistentFlags().BoolVar(&quiet, "quiet", false, "Suppress progress indicators and reduce output")
}

// Execute runs the root command.
func Execute() error {
	// Apply quiet mode to progress package - defer this to avoid overhead for --help
	progress.SetQuietMode(quiet)

	if err := rootCmd.Execute(); err != nil {
		// Check if it's a VMError with suggestions
		var vmErr *vmerrors.VMError
		if errors.As(err, &vmErr) {
			vmErr.Print()
		} else {
			output.Errorln("Error: " + err.Error())
		}
		return err
	}
	return nil
}

func init() {
	// Add persistent flags
	PersistentFlags(rootCmd)

	// Register core commands - these will load config as needed
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(sshCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(rebuildCmd)
	rootCmd.AddCommand(persistClaudeCmd)

	// Register template commands
	rootCmd.AddCommand(templateCmd)
	templateCmd.AddCommand(templateListCmd)
	templateCmd.AddCommand(templateShowCmd)

	// Register diagnostic commands
	rootCmd.AddCommand(doctorCmd)
	rootCmd.AddCommand(logsCmd)

	// Register completion command
	rootCmd.AddCommand(completionCmd)

	// Note: man page generation requires cobra.GenManDocs which is in a separate package
	// For now, we'll skip adding manCmd to keep the build working
	// rootCmd.AddCommand(manCmd)
}

// completionCmd represents the completion command
var completionCmd = &cobra.Command{
	Use:   "completion [shell]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for bash, zsh, or fish.

To load completions:

Bash:

  $ source <(vmdev completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ vmdev completion bash > /etc/bash_completion.d/vmdev
  # macOS:
  $ vmdev completion bash > /usr/local/etc/bash_completion.d/vmdev

Zsh:

  # If shell completion is not already enabled in your environment,
  # you will need to enable it.  You can execute the following once:

  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ vmdev completion zsh > "${fpath[1]}/_vmdev"

  # You will need to start a new shell for this setup to take effect.

Fish:

  $ vmdev completion fish | source

  # To load completions for each session, execute once:
  $ vmdev completion fish > ~/.config/fish/completions/vmdev.fish

Examples:
  vmdev completion bash
  vmdev completion zsh
  vmdev completion fish`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish"},
	Args:                  cobra.ExactValidArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			return rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			return rootCmd.GenFishCompletion(os.Stdout, true)
		}
		return nil
	},
}
