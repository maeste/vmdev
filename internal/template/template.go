package template

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/user/vmdev/pkg/types"
	"gopkg.in/yaml.v3"
)

// TemplateCategory represents the type of template
type TemplateCategory string

const (
	CategoryBase       TemplateCategory = "base"
	CategoryRuntime    TemplateCategory = "runtimes"
	CategoryAIProvider TemplateCategory = "ai-providers"
	CategoryZellij     TemplateCategory = "zellij-layouts"
)

// Manager handles template operations.
type Manager struct {
	templateDir string

	// Cached templates - lazy loaded
	templates     []types.Template
	templatesOnce sync.Once
	templatesErr  error

	// Cache for individual template loads
	templateCache      map[string]*types.Template
	templateCacheMutex sync.RWMutex
}

// NewManager creates a new template manager.
func NewManager(templateDir string) *Manager {
	return &Manager{
		templateDir:    templateDir,
		templateCache: make(map[string]*types.Template),
	}
}

// TemplateDir returns the template directory path.
func (m *Manager) TemplateDir() string {
	return m.templateDir
}

// Discover scans the templates directory and returns all available templates.
// Uses lazy initialization with caching for performance.
func (m *Manager) Discover() ([]types.Template, error) {
	m.templatesOnce.Do(func() {
		m.templates, m.templatesErr = m.discoverTemplates()
	})
	return m.templates, m.templatesErr
}

// discoverTemplates performs the actual template discovery logic.
func (m *Manager) discoverTemplates() ([]types.Template, error) {
	if _, err := os.Stat(m.templateDir); os.IsNotExist(err) {
		return []types.Template{}, nil
	}

	var templates []types.Template

	// Scan each category directory
	categories := []string{string(CategoryBase), string(CategoryRuntime), string(CategoryAIProvider), string(CategoryZellij)}

	for _, category := range categories {
		categoryPath := filepath.Join(m.templateDir, category)
		entries, err := os.ReadDir(categoryPath)
		if err != nil {
			continue // Skip categories that don't exist
		}

		for _, entry := range entries {
			if entry.IsDir() {
				tmpl, err := m.Load(fmt.Sprintf("%s/%s", category, entry.Name()))
				if err != nil {
					continue // Skip invalid templates
				}
				templates = append(templates, *tmpl)
			}
		}
	}

	return templates, nil
}

// DiscoverByCategory returns templates filtered by category.
func (m *Manager) DiscoverByCategory(category TemplateCategory) ([]types.Template, error) {
	all, err := m.Discover()
	if err != nil {
		return nil, err
	}

	var filtered []types.Template
	for _, t := range all {
		if string(t.Category) == string(category) {
			filtered = append(filtered, t)
		}
	}

	return filtered, nil
}

// Load reads a template from disk, including its metadata.
// Uses caching for performance - templates are cached after first load.
func (m *Manager) Load(name string) (*types.Template, error) {
	// Check cache first
	m.templateCacheMutex.RLock()
	if cached, ok := m.templateCache[name]; ok {
		m.templateCacheMutex.RUnlock()
		return cached, nil
	}
	m.templateCacheMutex.RUnlock()

	// Load the template
	tmpl, err := m.loadTemplate(name)

	// Cache the result (even on error to avoid repeated failures)
	if tmpl != nil || err != nil {
		m.templateCacheMutex.Lock()
		m.templateCache[name] = tmpl
		m.templateCacheMutex.Unlock()
	}

	return tmpl, err
}

// loadTemplate performs the actual template loading logic.
func (m *Manager) loadTemplate(name string) (*types.Template, error) {
	// Handle both "category/name" and just "name" formats
	var category, templateName string
	if strings.Contains(name, "/") {
		parts := strings.SplitN(name, "/", 2)
		category = parts[0]
		templateName = parts[1]
	} else {
		// Try to find the template in any category
		templateName = name
		category = ""
	}

	// Try to find the template
	if category == "" {
		// Search in all categories
		categories := []string{string(CategoryBase), string(CategoryRuntime), string(CategoryAIProvider), string(CategoryZellij)}
		for _, cat := range categories {
			tmpl, err := m.Load(filepath.Join(cat, templateName))
			if err == nil {
				return tmpl, nil
			}
		}
		return nil, fmt.Errorf("template %q not found", name)
	}

	templatePath := filepath.Join(m.templateDir, category, templateName)

	// Check if directory exists
	info, err := os.Stat(templatePath)
	if err != nil {
		return nil, fmt.Errorf("template %q not found: %w", name, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("template %q is not a directory", name)
	}

	// Try to load metadata from template.yaml
	metadataPath := filepath.Join(templatePath, "template.yaml")
	tmpl := &types.Template{
		Name:     templateName,
		Category: category,
	}

	if data, err := os.ReadFile(metadataPath); err == nil {
		// Parse YAML metadata
		var metadata TemplateMetadata
		if err := yaml.Unmarshal(data, &metadata); err == nil {
			tmpl.Description = metadata.Description
			tmpl.Requirements = metadata.Requirements
		}
	}

	// If no description from metadata, try to get from README
	if tmpl.Description == "" {
		readmePath := filepath.Join(templatePath, "README.md")
		if data, err := os.ReadFile(readmePath); err == nil {
			// Use first line of README as description
			lines := strings.Split(string(data), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line != "" && !strings.HasPrefix(line, "#") {
					tmpl.Description = line
					break
				}
			}
		}
	}

	return tmpl, nil
}

// Get is an alias for Load.
func (m *Manager) Get(name string) (*types.Template, error) {
	return m.Load(name)
}

// Compose generates the list of template references for a VM configuration.
func (m *Manager) Compose(config *types.VMConfig) ([]TemplateRef, error) {
	var refs []TemplateRef

	// Order: base → runtimes → ai-provider → layout

	// Add base template
	if config.Base != "" {
		refs = append(refs, TemplateRef{
			Path:        fmt.Sprintf("vmdev-templates.base.%s", config.Base),
			Category:    CategoryBase,
			Description: "Base system configuration",
		})
	}

	// Add runtime templates
	for _, runtime := range config.Runtimes {
		refs = append(refs, TemplateRef{
			Path:        fmt.Sprintf("vmdev-templates.runtimes.%s", runtime),
			Category:    CategoryRuntime,
			Description: fmt.Sprintf("Runtime: %s", runtime),
		})
	}

	// Add AI provider template
	if config.AIProvider != "" {
		refs = append(refs, TemplateRef{
			Path:        fmt.Sprintf("vmdev-templates.ai-providers.%s", config.AIProvider),
			Category:    CategoryAIProvider,
			Description: fmt.Sprintf("AI Provider: %s", config.AIProvider),
		})
	}

	return refs, nil
}

// TemplateRef represents a reference to a template in the flake.
type TemplateRef struct {
	Path        string
	Category    TemplateCategory
	Description string
}

// TemplateMetadata holds template metadata from template.yaml
type TemplateMetadata struct {
	Description  string             `yaml:"description"`
	Requirements []string           `yaml:"requirements"`
	Variables    []TemplateVariable `yaml:"variables"`
}

// TemplateVariable represents a configurable variable in a template
type TemplateVariable struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Default     string `yaml:"default"`
	Type        string `yaml:"type"` // string, number, boolean
}
