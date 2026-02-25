package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Template represents a VM template
type Template struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	KernelPath  string `json:"kernel_path"`
	RootfsPath  string `json:"rootfs_path"`
	VCPUs       int    `json:"vcpus"`
	Memory      int    `json:"memory_mib"`
}

// ListTemplates returns all available templates
func ListTemplates(templatesDir string) ([]Template, error) {
	entries, err := os.ReadDir(templatesDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read templates dir: %w", err)
	}

	var templates []Template
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		tplPath := filepath.Join(templatesDir, e.Name(), "template.json")
		data, err := os.ReadFile(tplPath)
		if err != nil {
			continue // Skip invalid templates
		}

		var tpl Template
		if err := json.Unmarshal(data, &tpl); err != nil {
			continue
		}
		tpl.Name = e.Name()
		templates = append(templates, tpl)
	}

	return templates, nil
}

// GetTemplate returns a specific template by name
func GetTemplate(templatesDir, name string) (*Template, error) {
	tplPath := filepath.Join(templatesDir, name, "template.json")
	data, err := os.ReadFile(tplPath)
	if err != nil {
		return nil, fmt.Errorf("template %q not found", name)
	}

	var tpl Template
	if err := json.Unmarshal(data, &tpl); err != nil {
		return nil, fmt.Errorf("invalid template: %w", err)
	}

	tpl.Name = name
	return &tpl, nil
}

// TemplateDir returns the path to the templates directory
func TemplateDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "vmdev", "templates")
}

// VMTemplateDir returns the path to a specific template
func VMTemplateDir(name string) string {
	return filepath.Join(TemplateDir(), name)
}
