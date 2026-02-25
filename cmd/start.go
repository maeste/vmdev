package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"vmdev/pkg/config"
	"vmdev/pkg/firecracker"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start [name]",
	Short: "Start a VM",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Load VM config
		vmDir := config.VMDir(name)
		vmCfg, err := config.LoadVMConfig(vmDir)
		if err != nil {
			return fmt.Errorf("failed to load VM config: %w", err)
		}

		// Check if already running
		if vmCfg.State == "running" {
			return fmt.Errorf("VM %q is already running (IP: %s)", name, vmCfg.IP)
		}

		// Load template for paths
		templatesDir := config.TemplateDir()
		tpl, err := config.GetTemplate(templatesDir, vmCfg.Template)
		if err != nil {
			return fmt.Errorf("failed to load template: %w", err)
		}

		// Get absolute paths
		kernelPath, err := filepath.Abs(tpl.KernelPath)
		if err != nil {
			return fmt.Errorf("failed to get kernel path: %w", err)
		}
		rootfsPath, err := filepath.Abs(tpl.RootfsPath)
		if err != nil {
			return fmt.Errorf("failed to get rootfs path: %w", err)
		}

		// Check files exist
		if _, err := os.Stat(kernelPath); err != nil {
			return fmt.Errorf("kernel not found: %s", kernelPath)
		}
		if _, err := os.Stat(rootfsPath); err != nil {
			return fmt.Errorf("rootfs not found: %s", rootfsPath)
		}

		// Generate VM IP
		vmIP := fmt.Sprintf("10.0.0.%d", 2)

		// Create Firecracker config file
		configPath, err := firecracker.CreateConfigFile(kernelPath, rootfsPath, vmIP, "tap0", vmCfg.VCPUs, vmCfg.Memory)
		if err != nil {
			return fmt.Errorf("failed to create config: %w", err)
		}
		defer os.Remove(configPath)

		// Start Firecracker - use absolute path for socket
		vmDirAbs, _ := filepath.Abs(vmDir)
		socketPath := filepath.Join(vmDirAbs, "firecracker.sock")
		firecrackerPath := findFirecracker()

		fcCmd, err := firecracker.StartWithConfig(firecrackerPath, socketPath, configPath)
		if err != nil {
			return fmt.Errorf("failed to start firecracker: %w", err)
		}

		// Save PID
		pidPath := filepath.Join(vmDir, "pid")
		os.WriteFile(pidPath, []byte(fmt.Sprintf("%d", fcCmd.Process.Pid)), 0644)

		// Update config
		vmCfg.State = "running"
		vmCfg.IP = vmIP
		if err := vmCfg.Save(vmDir); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("VM %q started successfully\n", name)
		fmt.Printf("  IP: %s\n", vmIP)
		fmt.Printf("  SSH: ssh vmdev@%s -p %d\n", vmIP, vmCfg.SSHPort)
		fmt.Printf("  Password: vmdev\n")

		// Inject credentials via SSH
		if vmCfg.Credentials != nil {
			if err := injectCredentials(vmCfg); err != nil {
				fmt.Printf("Warning: failed to inject credentials: %v\n", err)
			} else {
				fmt.Println("  Credentials: injected")
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}

func findFirecracker() string {
	// Check common locations
	paths := []string{
		"firecracker",
		"/usr/local/bin/firecracker",
		"/usr/bin/firecracker",
		os.ExpandEnv("$HOME/bin/firecracker"),
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	// Default to searching in PATH
	return "firecracker"
}

// injectCredentials injects credentials into the VM via SSH environment variables
func injectCredentials(vmCfg *config.VMConfig) error {
	// Load host credentials
	creds, err := config.LoadCredentials()
	if err != nil {
		return fmt.Errorf("no credentials configured: %w", err)
	}

	// Build environment variables to set
	var envVars []string

	if vmCfg.Credentials.AnthropicAPIKey && creds.AnthropicAPIKey != "" {
		envVars = append(envVars, fmt.Sprintf("ANTHROPIC_API_KEY=%s", creds.AnthropicAPIKey))
	}

	if vmCfg.Credentials.OpenAIAPIKey && creds.OpenAIAPIKey != "" {
		envVars = append(envVars, fmt.Sprintf("OPENAI_API_KEY=%s", creds.OpenAIAPIKey))
	}

	if vmCfg.Credentials.GitHubToken && creds.GitHubToken != "" {
		envVars = append(envVars, fmt.Sprintf("GITHUB_TOKEN=%s", creds.GitHubToken))
	}

	if vmCfg.Credentials.AWS && creds.AWS_ACCESS_KEY != "" {
		envVars = append(envVars, fmt.Sprintf("AWS_ACCESS_KEY_ID=%s", creds.AWS_ACCESS_KEY))
		envVars = append(envVars, fmt.Sprintf("AWS_SECRET_ACCESS_KEY=%s", creds.AWS_SECRET_KEY))
	}

	if len(envVars) == 0 {
		return nil // No credentials to inject
	}

	// SSH into VM and set environment variables persistently
	// We write to /etc/environment or ~/.profile for persistence
	for _, env := range envVars {
		idx := strings.Index(env, "=")
		key := env[:idx]

		// Use ssh to set the environment variable in the VM's shell profile
		sshCmd := exec.Command("ssh", "-o", "StrictHostKeyChecking=no",
			"-p", fmt.Sprintf("%d", vmCfg.SSHPort),
			fmt.Sprintf("vmdev@%s", vmCfg.IP),
			fmt.Sprintf("echo 'export %s' >> ~/.profile", env))

		if output, err := sshCmd.CombinedOutput(); err != nil {
			fmt.Printf("Debug: failed to set %s: %s\n", key, string(output))
		}
	}

	return nil
}
