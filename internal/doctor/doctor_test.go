package doctor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/pkg/types"
)

func TestResultString(t *testing.T) {
	tests := []struct {
		name     string
		result   Result
		expected string
	}{
		{
			name: "passed result",
			result: Result{
				Name:       "Test Check",
				Passed:     true,
				Message:    "Everything looks good",
				Suggestion: "",
			},
			expected: "Everything looks good",
		},
		{
			name: "failed result with suggestion",
			result: Result{
				Name:       "Test Check",
				Passed:     false,
				Message:    "Something is wrong",
				Suggestion: "Do this to fix it",
			},
			expected: "Something is wrong",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.result.Message
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestCountFailed(t *testing.T) {
	results := []Result{
		{Name: "a", Passed: true},
		{Name: "b", Passed: false},
		{Name: "c", Passed: true},
		{Name: "d", Passed: false},
	}

	if got := CountFailed(results); got != 2 {
		t.Errorf("CountFailed() = %d, want 2", got)
	}
}

func TestCountPassed(t *testing.T) {
	results := []Result{
		{Name: "a", Passed: true},
		{Name: "b", Passed: false},
		{Name: "c", Passed: true},
		{Name: "d", Passed: false},
	}

	if got := CountPassed(results); got != 2 {
		t.Errorf("CountPassed() = %d, want 2", got)
	}
}

func TestAllPassed(t *testing.T) {
	tests := []struct {
		name     string
		results  []Result
		expected bool
	}{
		{
			name: "all passed",
			results: []Result{
				{Name: "a", Passed: true},
				{Name: "b", Passed: true},
			},
			expected: true,
		},
		{
			name: "some failed",
			results: []Result{
				{Name: "a", Passed: true},
				{Name: "b", Passed: false},
			},
			expected: false,
		},
		{
			name: "all failed",
			results: []Result{
				{Name: "a", Passed: false},
				{Name: "b", Passed: false},
			},
			expected: false,
		},
		{
			name:     "empty results",
			results:  []Result{},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AllPassed(tt.results); got != tt.expected {
				t.Errorf("AllPassed() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNewChecker(t *testing.T) {
	checker := NewChecker()
	if checker == nil {
		t.Error("NewChecker() returned nil")
	}
	if checker.config != nil {
		t.Error("NewChecker() should return nil config by default")
	}
}

func TestCheckerWithConfig(t *testing.T) {
	cfg := &types.GlobalConfig{
		Version: "1.0",
		Paths: types.PathsConfig{
			Projects:  "/tmp/projects",
			Templates: "/tmp/templates",
			VMs:       "/tmp/vms",
			Secrets:   "/tmp/secrets",
		},
		Defaults: types.DefaultsConfig{
			BaseTemplate: "nixos",
			VCPUs:        4,
			Memory:       4096,
		},
	}

	checker := &Checker{config: cfg}
	if checker.config != cfg {
		t.Error("Checker.config not set correctly")
	}
}

func TestGetConfigPath(t *testing.T) {
	// This test just verifies the function doesn't panic
	// The actual path depends on the system
	_, err := GetConfigPath()
	if err != nil {
		t.Logf("GetConfigPath error (expected in some environments): %v", err)
	}
}

func TestMinimumConstants(t *testing.T) {
	if MinimumNixVersion != 210 {
		t.Errorf("MinimumNixVersion = %d, want 210", MinimumNixVersion)
	}
	if MinimumDiskSpaceGB != 10 {
		t.Errorf("MinimumDiskSpaceGB = %d, want 10", MinimumDiskSpaceGB)
	}
}

func TestCheckNames(t *testing.T) {
	if CheckNix != "Nix installed (>=2.10)" {
		t.Errorf("CheckNix = %q, want \"Nix installed (>=2.10)\"", CheckNix)
	}
	if CheckKVM != "KVM available" {
		t.Errorf("CheckKVM = %q, want \"KVM available\"", CheckKVM)
	}
	if CheckTools != "Required tools (git, ssh, zellij)" {
		t.Errorf("CheckTools = %q, want \"Required tools (git, ssh, zellij)\"", CheckTools)
	}
	if CheckTemplates != "Templates directory" {
		t.Errorf("CheckTemplates = %q, want \"Templates directory\"", CheckTemplates)
	}
	if CheckConfig != "Config file valid" {
		t.Errorf("CheckConfig = %q, want \"Config file valid\"", CheckConfig)
	}
	if CheckDiskSpace != "Sufficient disk space (>10GB)" {
		t.Errorf("CheckDiskSpace = %q, want \"Sufficient disk space (>10GB)\"", CheckDiskSpace)
	}
}

func TestResultFields(t *testing.T) {
	result := Result{
		Name:       "Test",
		Passed:     true,
		Message:    "Test message",
		Suggestion: "Test suggestion",
	}

	if result.Name != "Test" {
		t.Errorf("Result.Name = %q, want \"Test\"", result.Name)
	}
	if result.Passed != true {
		t.Errorf("Result.Passed = %v, want true", result.Passed)
	}
	if result.Message != "Test message" {
		t.Errorf("Result.Message = %q, want \"Test message\"", result.Message)
	}
	if result.Suggestion != "Test suggestion" {
		t.Errorf("Result.Suggestion = %q, want \"Test suggestion\"", result.Suggestion)
	}
}

// MockFileExists creates a temporary file for testing file existence checks
func TestTempFileCreation(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")

	if err := os.WriteFile(tmpFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		t.Error("Temp file should exist")
	}
}
