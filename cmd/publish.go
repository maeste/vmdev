package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"vmdev/pkg/config"

	"github.com/spf13/cobra"
)

var (
	publishTemplate string
)

var publishCmd = &cobra.Command{
	Use:   "publish [name]",
	Short: "Sync VM's .claude/ to template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Load VM config
		vmDir := config.VMDir(name)
		vmCfg, err := config.LoadVMConfig(vmDir)
		if err != nil {
			return fmt.Errorf("failed to load VM config: %w", err)
		}

		// Determine target template
		targetTemplate := publishTemplate
		if targetTemplate == "" {
			targetTemplate = vmCfg.Template
		}

		// Check if VM has .claude directory
		srcDir := filepath.Join(vmDir, ".claude")
		if _, err := os.Stat(srcDir); os.IsNotExist(err) {
			return fmt.Errorf("VM %q has no .claude/ directory", name)
		}

		// Check if template exists
		templateDir := config.VMTemplateDir(targetTemplate)
		if _, err := os.Stat(templateDir); os.IsNotExist(err) {
			return fmt.Errorf("template %q not found", targetTemplate)
		}

		// Copy .claude to template
		destDir := filepath.Join(templateDir, ".claude")

		// Remove existing .claude if it exists
		os.RemoveAll(destDir)

		if err := copyDir(srcDir, destDir); err != nil {
			return fmt.Errorf("failed to copy .claude to template: %w", err)
		}

		fmt.Printf("VM %q .claude/ synced to template %q\n", name, targetTemplate)
		return nil
	},
}

func init() {
	publishCmd.Flags().StringVarP(&publishTemplate, "template", "t", "", "Target template (default: VM's template)")
	rootCmd.AddCommand(publishCmd)
}
