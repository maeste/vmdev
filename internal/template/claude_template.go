package template

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/user/vmdev/pkg/types"
)

// ClaudeTemplateCategory is the category for Claude config templates
const ClaudeTemplateCategory = "claude-configs"

// ClaudeManager handles Claude configuration template operations.
type ClaudeManager struct {
	// Default templates - these are built-in and always available
	defaultTemplates []types.ClaudeConfigTemplate

	// Custom templates directory
	customTemplateDir string
}

// NewClaudeManager creates a new Claude template manager.
func NewClaudeManager(customTemplateDir string) *ClaudeManager {
	return &ClaudeManager{
		customTemplateDir: customTemplateDir,
		defaultTemplates: getDefaultClaudeTemplates(),
	}
}

// getDefaultClaudeTemplates returns the built-in Claude config templates.
func getDefaultClaudeTemplates() []types.ClaudeConfigTemplate {
	return []types.ClaudeConfigTemplate{
		{
			Name:        "default",
			Description: "Full Claude Code configuration with all settings",
			SourcePath:  "~/.claude",
		},
		{
			Name:        "minimal",
			Description: "Minimal Claude configuration for basic AI assistance",
			SourcePath:  "~/.claude",
		},
		{
			Name:        "coding",
			Description: "Optimized for software development with code-focused settings",
			SourcePath:  "~/.claude",
		},
	}
}

// List returns all available Claude config templates.
func (m *ClaudeManager) List() ([]types.ClaudeConfigTemplate, error) {
	var templates []types.ClaudeConfigTemplate

	// Add default templates
	templates = append(templates, m.defaultTemplates...)

	// Add custom templates from directory
	if m.customTemplateDir != "" {
		custom, err := m.loadCustomTemplates()
		if err != nil {
			return nil, err
		}
		templates = append(templates, custom...)
	}

	return templates, nil
}

// Get returns a specific Claude config template by name.
func (m *ClaudeManager) Get(name string) (*types.ClaudeConfigTemplate, error) {
	// Check default templates first
	for _, t := range m.defaultTemplates {
		if t.Name == name {
			return &t, nil
		}
	}

	// Check custom templates
	custom, err := m.loadCustomTemplates()
	if err != nil {
		return nil, err
	}
	for _, t := range custom {
		if t.Name == name {
			return &t, nil
		}
	}

	return nil, fmt.Errorf("Claude config template %q not found", name)
}

// loadCustomTemplates loads custom Claude config templates from the templates directory.
func (m *ClaudeManager) loadCustomTemplates() ([]types.ClaudeConfigTemplate, error) {
	if m.customTemplateDir == "" {
		return []types.ClaudeConfigTemplate{}, nil
	}

	dir := filepath.Join(m.customTemplateDir, ClaudeTemplateCategory)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return []types.ClaudeConfigTemplate{}, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var templates []types.ClaudeConfigTemplate
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		templatePath := filepath.Join(dir, entry.Name())
		template := types.ClaudeConfigTemplate{
			Name:        entry.Name(),
			SourcePath:  templatePath,
		}

		// Try to load description from metadata
		metadataPath := filepath.Join(templatePath, "template.yaml")
		if data, err := os.ReadFile(metadataPath); err == nil {
			var metadata ClaudeTemplateMetadata
			if err := types.YAMLUnmarshal(data, &metadata); err == nil {
				template.Description = metadata.Description
			}
		}

		// If no description from metadata, try README
		if template.Description == "" {
			readmePath := filepath.Join(templatePath, "README.md")
			if data, err := os.ReadFile(readmePath); err == nil {
				// Use first non-empty, non-heading line as description
				lines := splitLines(string(data))
				for _, line := range lines {
					line = trimSpace(line)
					if line != "" && !hasPrefix(line, "#") {
						template.Description = line
						break
					}
				}
			}
		}

		templates = append(templates, template)
	}

	return templates, nil
}

// ClaudeTemplateMetadata holds metadata for a Claude config template.
type ClaudeTemplateMetadata struct {
	Description string `yaml:"description"`
}

// Helper functions to avoid importing strings package
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}

func hasPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return s[:len(prefix)] == prefix
}
