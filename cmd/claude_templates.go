package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/internal/output"
	"github.com/user/vmdev/internal/template"
)

// ============ CLAUDE-TEMPLATES COMMAND ============

var claudeTemplatesCmd = &cobra.Command{
	Use:   "claude-templates",
	Short: "Manage Claude configuration templates",
	Long: `List and show Claude configuration templates for VMs.

Claude config templates allow you to share Claude Code configurations
with your VMs. You can use the default templates or create custom ones.

Examples:
  # List all available Claude config templates
  vmdev claude-templates list

  # Show details of a specific template
  vmdev claude-templates show default`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var claudeTemplatesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all Claude configuration templates",
	Long: `List all available Claude configuration templates.

Shows all available templates including:
  - default: Full Claude Code configuration
  - minimal: Basic AI assistance
  - coding: Development-optimized settings`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runClaudeTemplatesList()
	},
}

var claudeTemplatesShowCmd = &cobra.Command{
	Use:   "show <name>",
	Short: "Show details of a Claude configuration template",
	Long: `Show detailed information about a specific Claude configuration template.

Displays the template name, description, and source path.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runClaudeTemplatesShow(args[0])
	},
}

func init() {
	// Register claude-templates command
	rootCmd.AddCommand(claudeTemplatesCmd)
	claudeTemplatesCmd.AddCommand(claudeTemplatesListCmd)
	claudeTemplatesCmd.AddCommand(claudeTemplatesShowCmd)
}

func runClaudeTemplatesList() error {
	// Ensure color functions are initialized
	output.Infoln("")

	// Load config to get templates directory
	cfg, err := config.Load()
	if err != nil {
		// If config doesn't exist, use empty string for templates dir
		// This allows the command to work with default templates
	}

	// Create Claude template manager
	templatesDir := ""
	if cfg != nil {
		templatesDir = cfg.Paths.Templates
	}
	claudeMgr := template.NewClaudeManager(templatesDir)

	// List templates
	templates, err := claudeMgr.List()
	if err != nil {
		return err
	}

	if len(templates) == 0 {
		output.Infoln("No Claude config templates found.")
		return nil
	}

	// Print header
	fmt.Printf("%-15s %s\n", output.BoldHighlight("NAME"), output.BoldHighlight("DESCRIPTION"))

	// Print each template
	for _, t := range templates {
		fmt.Printf("%-15s %s\n", output.Highlight(t.Name), t.Description)
	}

	return nil
}

func runClaudeTemplatesShow(name string) error {
	// Ensure color functions are initialized
	output.Infoln("")

	// Load config to get templates directory
	cfg, err := config.Load()
	if err != nil {
		// If config doesn't exist, use empty string for templates dir
	}

	// Create Claude template manager
	templatesDir := ""
	if cfg != nil {
		templatesDir = cfg.Paths.Templates
	}
	claudeMgr := template.NewClaudeManager(templatesDir)

	// Get template
	t, err := claudeMgr.Get(name)
	if err != nil {
		// Check if the error is about template not found
		if os.IsNotExist(err) || err.Error() == "not found" {
			return fmt.Errorf("template %q not found", name)
		}
		return err
	}

	// Display template details
	fmt.Printf("%s\n", output.BoldHighlight("Claude Config Template: "+t.Name))
	fmt.Printf("\n%s\n", output.BoldHighlight("Description:"))
	fmt.Printf("  %s\n", t.Description)
	fmt.Printf("\n%s\n", output.BoldHighlight("Source Path:"))
	fmt.Printf("  %s\n", t.SourcePath)

	return nil
}
