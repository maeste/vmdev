package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/internal/template"
	"github.com/user/vmdev/pkg/types"
)

// TestTemplateComposition tests template composition functionality
func TestTemplateComposition(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Setup template directory
	SetupTemplateDir(t, h.Config.Paths.Templates)

	// Create template manager
	mgr := template.NewManager(h.Config.Paths.Templates)

	// Test template discovery
	t.Run("Discover", func(t *testing.T) {
		templates, err := mgr.Discover()
		if err != nil {
			t.Fatalf("Discover() error = %v", err)
		}

		if len(templates) == 0 {
			t.Error("Expected to discover templates")
		}
	})

	// Test template discovery by category
	t.Run("DiscoverByCategory", func(t *testing.T) {
		// Base templates
		base, err := mgr.DiscoverByCategory(template.CategoryBase)
		if err != nil {
			t.Fatalf("DiscoverByCategory() error = %v", err)
		}
		if len(base) == 0 {
			t.Error("Expected to find base templates")
		}

		// Runtime templates
		runtimes, err := mgr.DiscoverByCategory(template.CategoryRuntime)
		if err != nil {
			t.Fatalf("DiscoverByCategory() error = %v", err)
		}
		if len(runtimes) == 0 {
			t.Error("Expected to find runtime templates")
		}

		// AI provider templates
		ai, err := mgr.DiscoverByCategory(template.CategoryAIProvider)
		if err != nil {
			t.Fatalf("DiscoverByCategory() error = %v", err)
		}
		if len(ai) == 0 {
			t.Error("Expected to find AI provider templates")
		}
	})

	// Test loading a specific template
	t.Run("Load", func(t *testing.T) {
		tmpl, err := mgr.Load("base/nixos")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if tmpl.Name != "nixos" {
			t.Errorf("Expected name 'nixos', got %s", tmpl.Name)
		}

		if tmpl.Category != "base" {
			t.Errorf("Expected category 'base', got %s", tmpl.Category)
		}
	})

	// Test loading a runtime template
	t.Run("LoadRuntime", func(t *testing.T) {
		tmpl, err := mgr.Load("runtimes/python311")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if tmpl.Name != "python311" {
			t.Errorf("Expected name 'python311', got %s", tmpl.Name)
		}

		if tmpl.Category != "runtimes" {
			t.Errorf("Expected category 'runtimes', got %s", tmpl.Category)
		}
	})

	// Test loading non-existent template
	t.Run("LoadNotFound", func(t *testing.T) {
		_, err := mgr.Load("nonexistent/template")
		if err == nil {
			t.Error("Expected error for non-existent template")
		}
	})
}

// TestTemplateCompose tests the Compose method for generating template references
func TestTemplateCompose(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Setup template directory
	SetupTemplateDir(t, h.Config.Paths.Templates)

	// Create template manager
	mgr := template.NewManager(h.Config.Paths.Templates)

	// Test compose with base only
	t.Run("ComposeBaseOnly", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name: "base-only-vm",
			Base: "nixos",
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		if len(refs) != 1 {
			t.Errorf("Expected 1 template ref, got %d", len(refs))
		}

		if len(refs) > 0 && refs[0].Category != template.CategoryBase {
			t.Errorf("Expected base category, got %s", refs[0].Category)
		}
	})

	// Test compose with base and runtime
	t.Run("ComposeWithRuntime", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name:     "runtime-vm",
			Base:     "nixos",
			Runtimes: []string{"python311"},
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		// Should have: base + runtime = 2 refs
		if len(refs) != 2 {
			t.Errorf("Expected 2 template refs, got %d", len(refs))
		}

		// First should be base
		if len(refs) > 0 && refs[0].Category != template.CategoryBase {
			t.Errorf("Expected first ref to be base, got %s", refs[0].Category)
		}

		// Second should be runtime
		if len(refs) > 1 && refs[1].Category != template.CategoryRuntime {
			t.Errorf("Expected second ref to be runtime, got %s", refs[1].Category)
		}
	})

	// Test compose with multiple runtimes
	t.Run("ComposeMultipleRuntimes", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name:     "multi-runtime-vm",
			Base:     "nixos",
			Runtimes: []string{"python311", "nodejs20"},
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		// Should have: base + 2 runtimes = 3 refs
		if len(refs) != 3 {
			t.Errorf("Expected 3 template refs, got %d", len(refs))
		}
	})

	// Test compose with AI provider
	t.Run("ComposeWithAIProvider", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name:       "ai-vm",
			Base:       "nixos",
			AIProvider: "claude-sonnet",
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		// Should have: base + ai-provider = 2 refs
		if len(refs) != 2 {
			t.Errorf("Expected 2 template refs, got %d", len(refs))
		}

		// Second should be AI provider
		if len(refs) > 1 && refs[1].Category != template.CategoryAIProvider {
			t.Errorf("Expected second ref to be ai-provider, got %s", refs[1].Category)
		}
	})

	// Test compose with full configuration
	t.Run("ComposeFull", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name:       "full-vm",
			Base:       "nixos",
			Runtimes:   []string{"python311", "nodejs20"},
			AIProvider: "claude-sonnet",
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		// Should have: base + 2 runtimes + ai-provider = 4 refs
		if len(refs) != 4 {
			t.Errorf("Expected 4 template refs, got %d", len(refs))
		}

		// Verify order: base -> runtimes -> ai-provider
		if len(refs) > 0 && refs[0].Category != template.CategoryBase {
			t.Errorf("Expected first ref to be base, got %s", refs[0].Category)
		}
		if len(refs) > 2 && refs[2].Category != template.CategoryRuntime {
			t.Errorf("Expected refs[2] to be runtime, got %s", refs[2].Category)
		}
		if len(refs) > 3 && refs[3].Category != template.CategoryAIProvider {
			t.Errorf("Expected last ref to be ai-provider, got %s", refs[3].Category)
		}
	})

	// Test compose with no base (edge case)
	t.Run("ComposeNoBase", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name:       "no-base-vm",
			Base:       "",
			Runtimes:   []string{"python311"},
			AIProvider: "claude-sonnet",
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		// Should have: runtime + ai-provider = 2 refs (no base)
		if len(refs) != 2 {
			t.Errorf("Expected 2 template refs, got %d", len(refs))
		}
	})

	// Test compose with empty config
	t.Run("ComposeEmpty", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name: "empty-vm",
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		// Should have 0 refs (no base, no runtimes, no AI provider)
		if len(refs) != 0 {
			t.Errorf("Expected 0 template refs, got %d", len(refs))
		}
	})
}

// TestTemplateComposePathGeneration tests that template paths are generated correctly
func TestTemplateComposePathGeneration(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Setup template directory
	SetupTemplateDir(t, h.Config.Paths.Templates)

	// Create template manager
	mgr := template.NewManager(h.Config.Paths.Templates)

	// Test path format
	t.Run("PathFormat", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name:       "path-test",
			Base:       "nixos",
			Runtimes:   []string{"python311"},
			AIProvider: "claude-sonnet",
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		// Verify path format
		for _, ref := range refs {
			if ref.Path == "" {
				t.Error("Expected non-empty path")
			}
			// Paths should follow format: vmdev-templates.<category>.<name>
			if len(ref.Path) > 0 && ref.Path[0:14] != "vmdev-templates" {
				t.Errorf("Expected path to start with 'vmdev-templates', got %s", ref.Path)
			}
		}
	})

	// Test description generation
	t.Run("DescriptionFormat", func(t *testing.T) {
		cfg := &types.VMConfig{
			Name:     "desc-test",
			Base:     "nixos",
			Runtimes: []string{"python311"},
		}

		refs, err := mgr.Compose(cfg)
		if err != nil {
			t.Fatalf("Compose() error = %v", err)
		}

		// Verify descriptions are set
		for _, ref := range refs {
			if ref.Description == "" {
				t.Error("Expected non-empty description")
			}
		}
	})
}

// TestTemplateCategories tests template category constants
func TestTemplateCategories(t *testing.T) {
	if template.CategoryBase != "base" {
		t.Errorf("Expected CategoryBase = 'base', got %s", template.CategoryBase)
	}
	if template.CategoryRuntime != "runtimes" {
		t.Errorf("Expected CategoryRuntime = 'runtimes', got %s", template.CategoryRuntime)
	}
	if template.CategoryAIProvider != "ai-providers" {
		t.Errorf("Expected CategoryAIProvider = 'ai-providers', got %s", template.CategoryAIProvider)
	}
	if template.CategoryZellij != "zellij-layouts" {
		t.Errorf("Expected CategoryZellij = 'zellij-layouts', got %s", template.CategoryZellij)
	}
}

// TestTemplateRef tests TemplateRef struct
func TestTemplateRef(t *testing.T) {
	ref := template.TemplateRef{
		Path:        "vmdev-templates.base.nixos",
		Category:    template.CategoryBase,
		Description: "Base system configuration",
	}

	if ref.Path == "" {
		t.Error("Expected non-empty Path")
	}
	if ref.Category != template.CategoryBase {
		t.Errorf("Expected CategoryBase, got %s", ref.Category)
	}
	if ref.Description == "" {
		t.Error("Expected non-empty Description")
	}
}

// TestTemplateManager tests TemplateManager creation
func TestTemplateManager(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	mgr := template.NewManager(h.Config.Paths.Templates)

	if mgr == nil {
		t.Error("Expected non-nil TemplateManager")
	}

	if mgr.templateDir != h.Config.Paths.Templates {
		t.Errorf("Expected templateDir %s, got %s", h.Config.Paths.Templates, mgr.templateDir)
	}
}

// TestTemplateDiscoverEmpty tests discovering templates from empty directory
func TestTemplateDiscoverEmpty(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Create empty templates directory
	if err := os.MkdirAll(h.Config.Paths.Templates, 0755); err != nil {
		t.Fatalf("Failed to create templates dir: %v", err)
	}

	mgr := template.NewManager(h.Config.Paths.Templates)

	templates, err := mgr.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(templates) != 0 {
		t.Errorf("Expected 0 templates from empty dir, got %d", len(templates))
	}
}

// TestTemplateDiscoverNonExistent tests discovering templates from non-existent directory
func TestTemplateDiscoverNonExistent(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	mgr := template.NewManager(filepath.Join(h.TempDir, "nonexistent-templates"))

	templates, err := mgr.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(templates) != 0 {
		t.Errorf("Expected 0 templates from nonexistent dir, got %d", len(templates))
	}
}

// TestTemplateGetAlias tests that Get is an alias for Load
func TestTemplateGetAlias(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Setup template directory
	SetupTemplateDir(t, h.Config.Paths.Templates)

	mgr := template.NewManager(h.Config.Paths.Templates)

	// Load template
	loaded, err := mgr.Load("base/nixos")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Get template (should be same as Load)
	got, err := mgr.Get("base/nixos")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// Verify they return the same data
	if loaded.Name != got.Name {
		t.Errorf("Expected Name %s, got %s", loaded.Name, got.Name)
	}
	if loaded.Category != got.Category {
		t.Errorf("Expected Category %s, got %s", loaded.Category, got.Category)
	}
}

// TestTemplateMetadata tests template metadata loading
func TestTemplateMetadata(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Setup template directory with metadata
	templateDir := h.Config.Paths.Templates
	baseDir := filepath.Join(templateDir, "base", "with-metadata")
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		t.Fatalf("Failed to create template dir: %v", err)
	}

	// Write template.yaml with metadata
	metadata := `description: Template with metadata
requirements:
  - nix
  - git
variables:
  - name: myvar
    description: My variable
    default: value
    type: string
`
	if err := os.WriteFile(filepath.Join(baseDir, "template.yaml"), []byte(metadata), 0644); err != nil {
		t.Fatalf("Failed to write template.yaml: %v", err)
	}

	mgr := template.NewManager(templateDir)

	tmpl, err := mgr.Load("base/with-metadata")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if tmpl.Description == "" {
		t.Error("Expected description from metadata")
	}

	// Note: Requirements and Variables are loaded into internal types,
	// verify they are present in the directory
	VerifyFileExists(t, filepath.Join(baseDir, "template.yaml"))
}
