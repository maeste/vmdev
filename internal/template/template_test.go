package template

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/pkg/types"
)

func TestManager_Discover(t *testing.T) {
	// Create a temporary template directory
	tmpDir := t.TempDir()

	// Create template structure
	baseDir := filepath.Join(tmpDir, "base", "test")
	os.MkdirAll(baseDir, 0755)

	// Create a simple template (empty nix file is enough for discovery)
	os.WriteFile(filepath.Join(baseDir, "test.nix"), []byte(`{ pkgs, ... }: {}`), 0644)

	// Create manager and discover
	m := NewManager(tmpDir)
	templates, err := m.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(templates) == 0 {
		t.Error("Expected templates to be discovered")
	}
}

func TestManager_Load(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a template directory with metadata
	templateDir := filepath.Join(tmpDir, "base", "test")
	os.MkdirAll(templateDir, 0755)

	// Create metadata file
	metadata := `description: "Test template"
requirements:
  - nix
  - git
`
	os.WriteFile(filepath.Join(templateDir, "template.yaml"), []byte(metadata), 0644)

	m := NewManager(tmpDir)
	tmpl, err := m.Load("base/test")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if tmpl.Name != "test" {
		t.Errorf("Expected name 'test', got %q", tmpl.Name)
	}

	if tmpl.Description != "Test template" {
		t.Errorf("Expected description 'Test template', got %q", tmpl.Description)
	}

	if len(tmpl.Requirements) != 2 {
		t.Errorf("Expected 2 requirements, got %d", len(tmpl.Requirements))
	}
}

func TestManager_Load_NotFound(t *testing.T) {
	tmpDir := t.TempDir()

	m := NewManager(tmpDir)
	_, err := m.Load("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent template")
	}
}

func TestManager_Compose(t *testing.T) {
	m := NewManager("/tmp")

	config := &types.VMConfig{
		Name:       "test-vm",
		Base:       "dev-full",
		Runtimes:   []string{"python311", "nodejs20"},
		AIProvider: "claude-sonnet",
	}

	refs, err := m.Compose(config)
	if err != nil {
		t.Fatalf("Compose() error = %v", err)
	}

	// Check composition order: base -> runtime -> ai-provider
	if len(refs) != 4 {
		t.Errorf("Expected 4 template refs, got %d", len(refs))
	}

	// Verify first is base
	if len(refs) > 0 && refs[0].Path != "vmdev-templates.base.dev-full" {
		t.Errorf("Expected first ref to be base, got %q", refs[0].Path)
	}

	// Verify runtimes come after base
	foundRuntimes := false
	for i, ref := range refs {
		if ref.Category == "runtimes" {
			foundRuntimes = true
			if i == 0 {
				t.Error("Runtimes should not be first")
			}
		}
	}
	if !foundRuntimes {
		t.Error("Expected to find runtime templates")
	}
}

func TestManager_Compose_EmptyConfig(t *testing.T) {
	m := NewManager("/tmp")

	config := &types.VMConfig{
		Name: "test-vm",
	}

	refs, err := m.Compose(config)
	if err != nil {
		t.Fatalf("Compose() error = %v", err)
	}

	// Should have no refs for empty config
	if len(refs) != 0 {
		t.Errorf("Expected 0 refs for empty config, got %d", len(refs))
	}
}

func TestManager_Discover_Empty(t *testing.T) {
	tmpDir := t.TempDir()

	m := NewManager(tmpDir)
	templates, err := m.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(templates) != 0 {
		t.Errorf("Expected 0 templates for empty dir, got %d", len(templates))
	}
}

func TestTemplateCategories(t *testing.T) {
	tests := []struct {
		name     string
		category TemplateCategory
		expected string
	}{
		{"base", CategoryBase, "base"},
		{"runtime", CategoryRuntime, "runtimes"},
		{"ai-provider", CategoryAIProvider, "ai-providers"},
		{"zellij", CategoryZellij, "zellij-layouts"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.category) != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, tt.category)
			}
		})
	}
}
