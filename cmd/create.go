package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"vmdev/pkg/config"

	"github.com/spf13/cobra"
)

var (
	templateName string
	vcpus        int
	memory       int
)

var createCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new VM",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Check if VM already exists
		if config.VMExists(name) {
			return fmt.Errorf("VM %q already exists", name)
		}

		// Find available port
		port, err := config.FindAvailablePort(2222)
		if err != nil {
			return fmt.Errorf("failed to find available port: %w", err)
		}

		// Get template
		templatesDir := config.TemplateDir()
		tpl, err := config.GetTemplate(templatesDir, templateName)
		if err != nil {
			return fmt.Errorf("failed to get template: %w", err)
		}

		// Apply overrides
		if vcpus > 0 {
			tpl.VCPUs = vcpus
		}
		if memory > 0 {
			tpl.Memory = memory
		}

		// Create VM directory
		dir, err := config.EnsureVMDir(name)
		if err != nil {
			return err
		}

		// Copy template files
		if err := copyTemplateFiles(templatesDir, templateName, dir); err != nil {
			return fmt.Errorf("failed to copy template files: %w", err)
		}

		// Create VM config
		vmCfg := config.DefaultVMConfig(name, templateName)
		vmCfg.VCPUs = tpl.VCPUs
		vmCfg.Memory = tpl.Memory
		vmCfg.SSHPort = port

		// Save config
		if err := vmCfg.Save(dir); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("VM %q created successfully\n", name)
		fmt.Printf("  Template: %s\n", templateName)
		fmt.Printf("  VCPUs: %d\n", vmCfg.VCPUs)
		fmt.Printf("  Memory: %d MB\n", vmCfg.Memory)
		fmt.Printf("  SSH Port: %d\n", port)
		fmt.Printf("  Path: %s\n", dir)

		return nil
	},
}

func init() {
	createCmd.Flags().StringVarP(&templateName, "template", "t", "sandbox", "VM template to use")
	createCmd.Flags().IntVarP(&vcpus, "vcpus", "c", 0, "Number of vCPUs (0 = template default)")
	createCmd.Flags().IntVarP(&memory, "memory", "m", 0, "Memory in MB (0 = template default)")
	rootCmd.AddCommand(createCmd)
}

func copyTemplateFiles(templatesDir, templateName, destDir string) error {
	srcDir := filepath.Join(templatesDir, templateName)

	// Check if template directory exists
	if _, err := os.Stat(srcDir); os.IsNotExist(err) {
		return fmt.Errorf("template directory not found: %s", srcDir)
	}

	// Copy all files from template to VM directory
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if e.Name() == "template.json" {
			continue // Skip template.json
		}

		srcPath := filepath.Join(srcDir, e.Name())
		destPath := filepath.Join(destDir, e.Name())

		if e.IsDir() {
			err = copyDir(srcPath, destPath)
		} else {
			err = copyFile(srcPath, destPath)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

func copyDir(src, dst string) error {
	err := os.MkdirAll(dst, 0755)
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, e := range entries {
		srcPath := filepath.Join(src, e.Name())
		dstPath := filepath.Join(dst, e.Name())

		if e.IsDir() {
			err = copyDir(srcPath, dstPath)
		} else {
			err = copyFile(srcPath, dstPath)
		}

		if err != nil {
			return err
		}
	}

	return nil
}
