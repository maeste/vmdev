package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"vmdev/pkg/config"

	"github.com/spf13/cobra"
)

var templateCmd = &cobra.Command{
	Use:   "template",
	Short: "Manage VM templates",
}

var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all templates",
	Run: func(cmd *cobra.Command, args []string) {
		templatesDir := config.TemplateDir()

		entries, err := os.ReadDir(templatesDir)
		if err != nil {
			fmt.Println("No templates found")
			return
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tDESCRIPTION\tVCPUs\tMEMORY")

		for _, e := range entries {
			if !e.IsDir() {
				continue
			}

			tpl, err := config.GetTemplate(templatesDir, e.Name())
			if err != nil {
				continue
			}

			fmt.Fprintf(w, "%s\t%s\t%d\t%d MB\n", tpl.Name, tpl.Description, tpl.VCPUs, tpl.Memory)
		}
		w.Flush()
	},
}

var templateShowCmd = &cobra.Command{
	Use:   "show [name]",
	Short: "Show template details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		templatesDir := config.TemplateDir()

		tpl, err := config.GetTemplate(templatesDir, name)
		if err != nil {
			return fmt.Errorf("template %q not found: %w", name, err)
		}

		fmt.Printf("Name:        %s\n", tpl.Name)
		fmt.Printf("Description: %s\n", tpl.Description)
		fmt.Printf("VCPUs:       %d\n", tpl.VCPUs)
		fmt.Printf("Memory:      %d MB\n", tpl.Memory)
		fmt.Printf("Kernel:      %s\n", tpl.KernelPath)
		fmt.Printf("Rootfs:      %s\n", tpl.RootfsPath)

		// List template files
		templateDir := config.VMTemplateDir(name)
		entries, err := os.ReadDir(templateDir)
		if err != nil {
			return nil
		}

		fmt.Println("\nFiles:")
		for _, e := range entries {
			fmt.Printf("  - %s\n", e.Name())
		}

		return nil
	},
}

var templateDeleteCmd = &cobra.Command{
	Use:   "delete [name]",
	Short: "Delete a template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		templateDir := config.VMTemplateDir(name)

		// Check if template exists
		if _, err := os.Stat(templateDir); os.IsNotExist(err) {
			return fmt.Errorf("template %q not found", name)
		}

		// Confirm deletion
		fmt.Printf("Are you sure you want to delete template %q? [y/N]: ", name)
		var confirm string
		fmt.Scanln(&confirm)
		if confirm != "y" && confirm != "Y" {
			fmt.Println("Deletion cancelled")
			return nil
		}

		// Delete template directory
		if err := os.RemoveAll(templateDir); err != nil {
			return fmt.Errorf("failed to delete template: %w", err)
		}

		fmt.Printf("Template %q deleted successfully\n", name)
		return nil
	},
}

var templateCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new template from ~/.claude/",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		templateDir := config.VMTemplateDir(name)

		// Check if template already exists
		if _, err := os.Stat(templateDir); err == nil {
			return fmt.Errorf("template %q already exists", name)
		}

		// Source directory (user's claude settings)
		claudeDir := os.Getenv("HOME") + "/.claude"

		// Check if source exists
		if _, err := os.Stat(claudeDir); os.IsNotExist(err) {
			return fmt.Errorf("~/.claude directory not found")
		}

		// Create template directory
		if err := os.MkdirAll(templateDir, 0755); err != nil {
			return fmt.Errorf("failed to create template directory: %w", err)
		}

		// Copy ~/.claude/ to template
		if err := copyDir(claudeDir, templateDir); err != nil {
			os.RemoveAll(templateDir) // Clean up on error
			return fmt.Errorf("failed to copy claude directory: %w", err)
		}

		// Create template.json
		tpl := &config.Template{
			Name:        name,
			Description: "Template created from ~/.claude/",
			VCPUs:       2,
			Memory:      2048,
			KernelPath:  "/usr/bin/firecracker",
			RootfsPath:  "",
		}

		tplPath := templateDir + "/template.json"
		data, err := json.MarshalIndent(tpl, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal template: %w", err)
		}

		if err := os.WriteFile(tplPath, data, 0644); err != nil {
			return fmt.Errorf("failed to write template.json: %w", err)
		}

		fmt.Printf("Template %q created successfully\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(templateCmd)
	templateCmd.AddCommand(templateListCmd)
	templateCmd.AddCommand(templateShowCmd)
	templateCmd.AddCommand(templateDeleteCmd)
	templateCmd.AddCommand(templateCreateCmd)
}
