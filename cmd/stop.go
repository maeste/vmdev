package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"vmdev/pkg/config"

	"github.com/spf13/cobra"
)

var (
	stopSave bool
)

var stopCmd = &cobra.Command{
	Use:   "stop [name]",
	Short: "Stop a running VM",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Load VM config
		vmDir := config.VMDir(name)
		vmCfg, err := config.LoadVMConfig(vmDir)
		if err != nil {
			return fmt.Errorf("failed to load VM config: %w", err)
		}

		// Check if running
		if vmCfg.State != "running" {
			return fmt.Errorf("VM %q is not running (state: %s)", name, vmCfg.State)
		}

		// Try graceful shutdown via SSH
		fmt.Printf("Attempting graceful shutdown of VM %q...\n", name)
		graceful := tryGracefulShutdown(vmCfg.IP, vmCfg.SSHPort)

		if !graceful {
			fmt.Println("Graceful shutdown failed, forcing stop...")
		}

		// Force kill if still running
		pidPath := filepath.Join(vmDir, "pid")
		if data, err := os.ReadFile(pidPath); err == nil {
			var pid int
			fmt.Sscanf(string(data), "%d", &pid)
			if proc, err := os.FindProcess(pid); err == nil {
				proc.Kill()
			}
		}

		// Cleanup socket
		socketPath := filepath.Join(vmDir, "firecracker.sock")
		os.Remove(socketPath)
		os.Remove(pidPath)

		// Optionally save .claude to template
		if stopSave {
			if err := saveVMConfigToTemplate(vmDir, vmCfg.Template); err != nil {
				fmt.Printf("Warning: failed to save VM config to template: %v\n", err)
			} else {
				fmt.Println("VM config saved to template")
			}
		}

		// Update config
		vmCfg.State = "stopped"
		if err := vmCfg.Save(vmDir); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("VM %q stopped successfully\n", name)
		return nil
	},
}

func init() {
	stopCmd.Flags().BoolVarP(&stopSave, "save", "s", false, "Save VM .claude/ to template")
	rootCmd.AddCommand(stopCmd)
}

// saveVMConfigToTemplate copies the VM's .claude/ directory to the template
func saveVMConfigToTemplate(vmDir, templateName string) error {
	srcDir := filepath.Join(vmDir, ".claude")
	if _, err := os.Stat(srcDir); os.IsNotExist(err) {
		return nil // No .claude directory to save
	}

	destDir := filepath.Join(config.TemplateDir(), templateName, ".claude")
	return copyDir(srcDir, destDir)
}

func tryGracefulShutdown(ip string, port int) bool {
	// Try to run shutdown command via SSH
	// This requires SSH access to the VM
	// For now, we'll just return false to force kill
	// A proper implementation would SSH in and run sudo shutdown

	// Wait a bit to see if the VM shuts down on its own
	time.Sleep(2 * time.Second)

	// Check if still running by pinging
	cmd := exec.Command("ping", "-c", "1", "-W", "1", ip)
	if err := cmd.Run(); err != nil {
		// VM is down
		return true
	}

	return false
}
