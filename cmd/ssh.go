package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"vmdev/pkg/config"

	"github.com/spf13/cobra"
)

var sshCmd = &cobra.Command{
	Use:   "ssh [name]",
	Short: "SSH into a VM",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Load VM config
		vmDir := config.VMDir(name)
		cfg, err := config.LoadVMConfig(vmDir)
		if err != nil {
			return fmt.Errorf("failed to load VM config: %w", err)
		}

		// Check if running
		if cfg.State != "running" {
			return fmt.Errorf("VM %q is not running (state: %s)", name, cfg.State)
		}

		// SSH into the VM
		// Use host IP since we're using tap networking
		sshCmd := exec.Command("ssh", "-o", "StrictHostKeyChecking=no",
			fmt.Sprintf("vmdev@%s", cfg.IP))
		sshCmd.Stdin = os.Stdin
		sshCmd.Stdout = os.Stdout
		sshCmd.Stderr = os.Stderr

		if err := sshCmd.Run(); err != nil {
			return fmt.Errorf("SSH connection failed: %w", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(sshCmd)
}
