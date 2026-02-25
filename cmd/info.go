package cmd

import (
	"fmt"

	"vmdev/pkg/config"

	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info [name]",
	Short: "Show detailed VM information",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Load VM config
		vmDir := config.VMDir(name)
		cfg, err := config.LoadVMConfig(vmDir)
		if err != nil {
			return fmt.Errorf("failed to load VM config: %w", err)
		}

		// Display VM info
		fmt.Printf("Name:     %s\n", cfg.Name)
		fmt.Printf("Template: %s\n", cfg.Template)
		fmt.Printf("State:    %s\n", cfg.State)
		fmt.Printf("VCPUs:    %d\n", cfg.VCPUs)
		fmt.Printf("Memory:   %d MB\n", cfg.Memory)
		fmt.Printf("SSH Port: %d\n", cfg.SSHPort)
		fmt.Printf("IP:       %s\n", cfg.IP)
		fmt.Printf("Created:  %s\n", cfg.Created)
		if !cfg.LastBoot.IsZero() {
			fmt.Printf("Last Boot: %s\n", cfg.LastBoot)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}
