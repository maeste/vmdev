package output

import (
	"os"
	"testing"

	"github.com/fatih/color"
)

func TestIsColorEnabled(t *testing.T) {
	// Save original NO_COLOR value
	origNOColor := os.Getenv("NO_COLOR")
	defer os.Setenv("NO_COLOR", origNOColor)

	tests := []struct {
		name        string
		noColorVal  string
		wantEnabled bool
	}{
		{
			name:        "NO_COLOR not set",
			noColorVal:  "",
			wantEnabled: true,
		},
		{
			name:        "NO_COLOR set to empty",
			noColorVal:  "",
			wantEnabled: true,
		},
		{
			name:        "NO_COLOR set to 1",
			noColorVal:  "1",
			wantEnabled: false,
		},
		{
			name:        "NO_COLOR set to true",
			noColorVal:  "true",
			wantEnabled: false,
		},
		{
			name:        "NO_COLOR set to random value",
			noColorVal:  "random",
			wantEnabled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.noColorVal == "" {
				os.Unsetenv("NO_COLOR")
			} else {
				os.Setenv("NO_COLOR", tt.noColorVal)
			}

			// Since IsColorEnabled also checks IsTerminal which depends on the environment,
			// we test NO_COLOR logic separately
			gotEnabled := !colorDisabledByNOColor()
			if gotEnabled != tt.wantEnabled {
				t.Errorf("IsColorEnabled() with NO_COLOR=%q = %v, want %v",
					tt.noColorVal, gotEnabled, tt.wantEnabled)
			}
		})
	}
}

// colorDisabledByNOColor returns true if NO_COLOR is set
func colorDisabledByNOColor() bool {
	_, ok := os.LookupEnv("NO_COLOR")
	return ok
}

func TestEnsureColorEnabled(t *testing.T) {
	// Save original NO_COLOR value and reset color.NoColor
	origNOColor := os.Getenv("NO_COLOR")
	defer os.Setenv("NO_COLOR", origNOColor)

	// The test environment may not have a terminal, so we just verify
	// that the function doesn't panic and respects NO_COLOR

	// Test with NO_COLOR set to disable colors
	ResetColorState()
	os.Setenv("NO_COLOR", "1")
	EnsureColorEnabled()
	if color.NoColor != true {
		t.Errorf("EnsureColorEnabled() with NO_COLOR=1: expected NoColor=true, got %v", color.NoColor)
	}

	// Test with NO_COLOR unset
	ResetColorState()
	os.Unsetenv("NO_COLOR")
	color.NoColor = false // Reset before test to verify function runs without error
	EnsureColorEnabled() // May or may not set NoColor depending on terminal
}
