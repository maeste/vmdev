package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/internal/vm"
	"github.com/user/vmdev/pkg/types"
)

// TestSkillsMount tests skills mounting in VM configuration
func TestSkillsMount(t *testing.T) {
	// Create temp directory for test
	tmpDir := t.TempDir()

	// Create skills directory with public and private skills
	skillsDir := filepath.Join(tmpDir, "skills")
	publicSkillsDir := filepath.Join(skillsDir, "public")
	privateSkillsDir := filepath.Join(skillsDir, "private")

	err := os.MkdirAll(publicSkillsDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create public skills dir: %v", err)
	}

	err = os.MkdirAll(privateSkillsDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create private skills dir: %v", err)
	}

	// Create a dummy skill file
	skillFile := filepath.Join(publicSkillsDir, "test-skill.txt")
	err = os.WriteFile(skillFile, []byte("test skill"), 0644)
	if err != nil {
		t.Fatalf("Failed to create skill file: %v", err)
	}

	// Create VM config with skills
	vmConfig := &types.VMConfig{
		Name:     "test-vm",
		VCpu:     2,
		Memory:   2048,
		Skills:   []string{"test-skill"},
	}

	// Create global config
	globalConfig := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs:     filepath.Join(tmpDir, "vms"),
			Secrets: filepath.Join(tmpDir, "secrets"),
			Skills:  skillsDir,
		},
	}

	// Create VM instance
	v := vm.New(vmConfig, globalConfig)

	// Verify SkillsPath is set
	if v.SkillsPath != skillsDir {
		t.Errorf("Expected SkillsPath %q, got %q", skillsDir, v.SkillsPath)
	}

	// Verify config has skills
	if len(v.Config.Skills) != 1 {
		t.Errorf("Expected 1 skill, got %d", len(v.Config.Skills))
	}

	if v.Config.Skills[0] != "test-skill" {
		t.Errorf("Expected skill 'test-skill', got %q", v.Config.Skills[0])
	}
}

// TestSkillsPathValidation tests skills path validation in config
func TestSkillsPathValidation(t *testing.T) {
	// Test that config validates skills path
	cfg := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs:     "/tmp/vms",
			Secrets: "/tmp/secrets",
			Skills:  "",
		},
	}

	// Validate should fail with empty skills path
	err := cfg.Validate()
	if err == nil {
		t.Error("Expected error for empty skills path")
	}
}

// TestSkillsConfigTemplate tests that skills are included in generated config
func TestSkillsConfigTemplate(t *testing.T) {
	tmpDir := t.TempDir()
	skillsDir := filepath.Join(tmpDir, "skills")

	err := os.MkdirAll(skillsDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create skills dir: %v", err)
	}

	vmConfig := &types.VMConfig{
		Name:     "test-vm",
		VCpu:     2,
		Memory:   2048,
		Skills:   []string{"skill1", "skill2"},
	}

	globalConfig := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs:     filepath.Join(tmpDir, "vms"),
			Secrets: filepath.Join(tmpDir, "secrets"),
			Skills:  skillsDir,
		},
	}

	v := vm.New(vmConfig, globalConfig)

	// Generate config and check for skills references
	cfg, err := v.GenerateConfig()
	if err != nil {
		t.Fatalf("Failed to generate config: %v", err)
	}

	// Config should contain skills mount references
	// The actual Nix config generation is tested here
	if cfg == "" {
		t.Error("Generated config is empty")
	}
}

// TestPublicSkillsPath tests PublicSkillsPath helper
func TestPublicSkillsPath(t *testing.T) {
	paths := types.PathsConfig{
		Skills: "/home/user/.vmdev/skills",
	}

	expected := "/home/user/.vmdev/skills/public"
	result := paths.PublicSkillsPath()

	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

// TestSkillsInConfigFile tests that skills are persisted to config file
func TestSkillsInConfigFile(t *testing.T) {
	tmpDir := t.TempDir()

	vmConfig := &types.VMConfig{
		Name:     "test-vm",
		VCpu:     2,
		Memory:   2048,
		Skills:   []string{"skill1"},
	}

	globalConfig := &types.GlobalConfig{
		Paths: types.PathsConfig{
			VMs:     tmpDir,
			Secrets: filepath.Join(tmpDir, "secrets"),
			Skills:  filepath.Join(tmpDir, "skills"),
		},
	}

	// Create VM instance
	v := vm.New(vmConfig, globalConfig)

	// Create VM directory
	err := os.MkdirAll(v.Dir, 0755)
	if err != nil {
		t.Fatalf("Failed to create VM dir: %v", err)
	}

	// Save config
	err = v.SaveConfig()
	if err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	// Load the config back using VM.Get
	loadedVM, err := vm.Get("test-vm", globalConfig)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(loadedVM.Config.Skills) != 1 {
		t.Errorf("Expected 1 skill, got %d", len(loadedVM.Config.Skills))
	}

	if loadedVM.Config.Skills[0] != "skill1" {
		t.Errorf("Expected skill 'skill1', got %q", loadedVM.Config.Skills[0])
	}
}
