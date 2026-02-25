package cmd

import (
	"fmt"
	"os"

	"vmdev/pkg/config"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [name]",
	Short: "Delete a VM",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Load VM config to check state
		vmDir := config.VMDir(name)
		cfg, err := config.LoadVMConfig(vmDir)
		if err != nil {
			return fmt.Errorf("VM %q not found", name)
		}

		// Check if running
		if cfg.State == "running" {
			return fmt.Errorf("cannot delete running VM %q; stop it first", name)
		}

		// Confirm deletion
		fmt.Printf("Are you sure you want to delete VM %q? [y/N]: ", name)
		var confirm string
		fmt.Scanln(&confirm)
		if confirm != "y" && confirm != "Y" {
			fmt.Println("Deletion cancelled")
			return nil
		}

		// Delete VM directory
		if err := os.RemoveAll(vmDir); err != nil {
			return fmt.Errorf("failed to delete VM: %w", err)
		}

		fmt.Printf("VM %q deleted successfully\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
