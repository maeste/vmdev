package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string
var verboseFlag bool
var quietFlag bool

var rootCmd = &cobra.Command{
	Use:   "vmdev",
	Short: "vmdev - Firecracker VM management CLI",
	Long: `vmdev is a command-line tool for managing Firecracker microVMs.

Quick start:
  vmdev create myvm    Create a new VM
  vmdev start myvm    Start a VM
  vmdev stop myvm     Stop a VM
  vmdev list          List all VMs
  vmdev template      Manage VM templates`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.vmdev.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verboseFlag, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVarP(&quietFlag, "quiet", "q", false, "quiet output (errors only)")

	// Add completion command
	rootCmd.AddCommand(&cobra.Command{
		Use:   "completion [shell]",
		Short: "Generate shell completion scripts",
		Long: `To load completions:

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
`,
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
	})
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".vmdev")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
