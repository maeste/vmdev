package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"
	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/internal/errors"
	"github.com/user/vmdev/internal/output"
	"github.com/user/vmdev/internal/template"
	"github.com/user/vmdev/pkg/types"
)

var templateListFlags struct {
	typeFilter string
}

var templateCmd = &cobra.Command{
	Use:   "template",
	Short: "Manage VM templates",
	Long: `Commands for viewing and managing VM templates.

Templates are used to customize VM configurations with predefined
settings for base system, runtimes, AI providers, and terminal layouts.

Available template categories:
  - base: Base system configurations (e.g., nixos)
  - runtimes: Programming language runtimes (e.g., python311, nodejs20)
  - ai-providers: AI assistant configurations (e.g., claude, openai)
  - zellij-layouts: Terminal multiplexer layouts

Examples:
  # List all available templates
  vmdev template list

  # List templates by category
  vmdev template list --type runtimes

  # Show template details
  vmdev template show python311`,
}

var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available VM templates",
	Long: `List all available VM templates grouped by category.

Shows template name and description for each available template.

Examples:
  # List all templates
  vmdev template list

  # Filter by category
  vmdev template list --type runtimes
  vmdev template list --type ai-providers`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTemplateList(templateListFlags.typeFilter)
	},
}

func init() {
	templateListCmd.Flags().StringVar(&templateListFlags.typeFilter, "type", "", "Filter by category (base, runtimes, ai-providers, zellij-layouts)")
}

func runTemplateList(typeFilter string) error {
	// Load config to get template directory
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	// Create template manager
	tmplManager := template.NewManager(cfg.Paths.Templates)

	// Get templates - either filtered or all
	var templates []types.Template
	if typeFilter != "" {
		// Validate category
		validCategories := []string{"base", "runtimes", "ai-providers", "zellij-layouts"}
		valid := false
		for _, cat := range validCategories {
			if typeFilter == cat {
				valid = true
				break
			}
		}
		if !valid {
			return errors.TemplateCategoryInvalid(typeFilter)
		}

		tmpls, err := tmplManager.DiscoverByCategory(template.TemplateCategory(typeFilter))
		if err != nil {
			return errors.OperationFailed("discovering templates", err)
		}
		templates = tmpls
	} else {
		tmpls, err := tmplManager.Discover()
		if err != nil {
			return errors.OperationFailed("discovering templates", err)
		}
		templates = tmpls
	}

	// Check if any templates found
	if len(templates) == 0 {
		output.Infoln("No templates found.")
		return nil
	}

	// Group templates by category
	templatesByCategory := make(map[string][]types.Template)
	for _, t := range templates {
		templatesByCategory[t.Category] = append(templatesByCategory[t.Category], t)
	}

	// Define category order
	categoryOrder := []string{"base", "runtimes", "ai-providers", "zellij-layouts"}

	// Print templates grouped by category
	for _, category := range categoryOrder {
		tmpls, exists := templatesByCategory[category]
		if !exists || len(tmpls) == 0 {
			continue
		}

		// Sort templates by name
		sort.Slice(tmpls, func(i, j int) bool {
			return tmpls[i].Name < tmpls[j].Name
		})

		// Print category header
		fmt.Printf("\n%s\n", output.BoldHighlight(category))

		// Print header
		fmt.Printf("%-25s %s\n", output.BoldHighlight("NAME"), output.BoldHighlight("DESCRIPTION"))
		fmt.Printf("%-25s %s\n", output.BoldHighlight("----"), output.BoldHighlight("-----------"))

		// Print each template
		for _, t := range tmpls {
			desc := t.Description
			if desc == "" {
				desc = "-"
			}
			fmt.Printf("%-25s %s\n", output.Highlight(t.Name), desc)
		}
	}

	fmt.Println()
	return nil
}

var templateShowCmd = &cobra.Command{
	Use:   "show <name>",
	Short: "Show details of a specific template",
	Long: `Show detailed information about a specific template.

Displays template name, category, description, requirements, and
the Nix configuration content if available.

Examples:
  # Show template details
  vmdev template show nixos

  # Show with full category path
  vmdev template show base/nixos

  # Show runtime template
  vmdev template show python311`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTemplateShow(args[0])
	},
}

func runTemplateShow(name string) error {
	// Load config to get template directory
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	// Check if templates directory exists
	if _, err := os.Stat(cfg.Paths.Templates); os.IsNotExist(err) {
		return errors.TemplateNotFound(name)
	}

	// Create template manager
	tmplManager := template.NewManager(cfg.Paths.Templates)

	// Load the template
	tmpl, err := tmplManager.Load(name)
	if err != nil {
		return errors.TemplateNotFound(name)
	}

	// Display template details
	output.BoldHighlightln("Template: " + tmpl.Name)
	fmt.Printf("Category: %s\n", tmpl.Category)

	if tmpl.Description != "" {
		fmt.Printf("\nDescription:\n%s\n", tmpl.Description)
	}

	if len(tmpl.Requirements) > 0 {
		fmt.Printf("\nRequirements:\n")
		for _, req := range tmpl.Requirements {
			fmt.Printf("  - %s\n", req)
		}
	}

	// Try to display the template content
	// Look for the template directory and display .nix files
	templatePath := filepath.Join(cfg.Paths.Templates, tmpl.Category, tmpl.Name)

	// Try common nix file names
	nixFiles := []string{tmpl.Name + ".nix", "configuration.nix", "default.nix"}
	var content []byte
	var contentPath string

	for _, nixFile := range nixFiles {
		nixPath := filepath.Join(templatePath, nixFile)
		if data, err := os.ReadFile(nixPath); err == nil {
			content = data
			contentPath = nixPath
			break
		}
	}

	if content != nil {
		fmt.Printf("\nTemplate Content (%s):\n", filepath.Base(contentPath))
		fmt.Println("```nix")
		fmt.Print(string(content))
		fmt.Println("```")
	} else {
		fmt.Printf("\n(No template content file found in %s)\n", templatePath)
	}

	return nil
}
