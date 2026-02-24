package progress

import (
	"os"
	"testing"
	"time"
)

func TestSpinnerLifecycle(t *testing.T) {
	// Save original env
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	// Set quiet mode to avoid terminal output during test
	QuietMode = true

	spinner := NewSpinner("Testing...")
	if spinner == nil {
		t.Fatal("NewSpinner returned nil")
	}

	// Test Start/Stop
	spinner.Start()
	if !spinner.running {
		t.Error("Spinner should be running after Start")
	}
	spinner.Stop()
	if spinner.running {
		t.Error("Spinner should not be running after Stop")
	}
}

func TestSpinnerMessageUpdate(t *testing.T) {
	QuietMode = true

	spinner := NewSpinner("Initial message")
	spinner.Message("Updated message")

	spinner.Start()
	time.Sleep(50 * time.Millisecond)
	spinner.Stop()
}

func TestProgressBarLifecycle(t *testing.T) {
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	QuietMode = true

	bar := NewProgressBar("Testing...", 100)
	if bar == nil {
		t.Fatal("NewProgressBar returned nil")
	}

	if bar.total != 100 {
		t.Errorf("Expected total 100, got %d", bar.total)
	}

	bar.Start()
	if !bar.running {
		t.Error("ProgressBar should be running after Start")
	}
	bar.Stop()
	if bar.running {
		t.Error("ProgressBar should not be running after Stop")
	}
}

func TestProgressBarUpdate(t *testing.T) {
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	QuietMode = true

	bar := NewProgressBar("Testing...", 100)

	bar.Update(25)
	if bar.current != 25 {
		t.Errorf("Expected current 25, got %d", bar.current)
	}

	bar.Update(25)
	if bar.current != 50 {
		t.Errorf("Expected current 50, got %d", bar.current)
	}

	bar.Set(75)
	if bar.current != 75 {
		t.Errorf("Expected current 75, got %d", bar.current)
	}

	// Test overflow protection
	bar.Update(100)
	if bar.current != 100 {
		t.Errorf("Expected current 100, got %d", bar.current)
	}
}

func TestProgressBarOverflow(t *testing.T) {
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	QuietMode = true

	bar := NewProgressBar("Testing...", 50)

	bar.Set(100)
	if bar.current != 50 {
		t.Errorf("Expected current 50 (capped), got %d", bar.current)
	}
}

func TestEstimateBuildProgress(t *testing.T) {
	tests := []struct {
		name     string
		runtimes []string
		hasAI    bool
		wantMin  int
	}{
		{"empty", []string{}, false, 10},
		{"one runtime", []string{"python"}, false, 15},
		{"multiple runtimes", []string{"python", "nodejs", "go"}, false, 25},
		{"with ai", []string{}, true, 20},
		{"full", []string{"python", "nodejs"}, true, 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EstimateBuildProgress(tt.runtimes, tt.hasAI)
			if result < tt.wantMin {
				t.Errorf("EstimateBuildProgress() = %d, want >= %d", result, tt.wantMin)
			}
		})
	}
}

func TestQuietMode(t *testing.T) {
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	// Reset to default before test
	QuietMode = false

	// Test default
	if QuietMode != false {
		t.Error("Default QuietMode should be false")
	}

	// Test SetQuietMode
	SetQuietMode(true)
	if !IsQuietMode() {
		t.Error("IsQuietMode should return true after SetQuietMode(true)")
	}

	SetQuietMode(false)
	if IsQuietMode() {
		t.Error("IsQuietMode should return false after SetQuietMode(false)")
	}
}

func TestWithSpinner(t *testing.T) {
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	QuietMode = true

	err := WithSpinner("Test operation", func() error {
		return nil
	})
	if err != nil {
		t.Errorf("WithSpinner returned error: %v", err)
	}
}

func TestWithSpinnerError(t *testing.T) {
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	QuietMode = true

	testErr := &testError{"test error"}
	err := WithSpinner("Test operation", func() error {
		return testErr
	})
	if err == nil {
		t.Error("WithSpinner should return error")
	}
}

func TestWithProgressBar(t *testing.T) {
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	QuietMode = true

	err := WithProgressBar("Test operation", 100, func(bar *ProgressBar) error {
		bar.Update(50)
		bar.Update(50)
		return nil
	})
	if err != nil {
		t.Errorf("WithProgressBar returned error: %v", err)
	}
}

func TestWithProgressBarError(t *testing.T) {
	origQuiet := QuietMode
	defer func() { QuietMode = origQuiet }()

	QuietMode = true

	testErr := &testError{"test error"}
	err := WithProgressBar("Test operation", 100, func(bar *ProgressBar) error {
		bar.Update(50)
		return testErr
	})
	if err == nil {
		t.Error("WithProgressBar should return error")
	}
}

func TestGetTerminalWidth(t *testing.T) {
	// Test that getTerminalWidth returns a reasonable value
	width := getTerminalWidth()
	if width <= 0 {
		t.Errorf("getTerminalWidth should return positive value, got %d", width)
	}
	if width > 200 {
		t.Errorf("getTerminalWidth should return reasonable max value, got %d", width)
	}
}

func TestParseInt(t *testing.T) {
	tests := []struct {
		input   string
		wantVal int
		wantOk  bool
	}{
		{"0", 0, true},
		{"123", 123, true},
		{"1000", 1000, true},
		{"", 0, false},
		{"abc", 0, false},
		{"12a", 0, false},
		{"-5", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			val, ok := parseInt(tt.input)
			if ok != tt.wantOk {
				t.Errorf("parseInt(%q) ok = %v, want %v", tt.input, ok, tt.wantOk)
			}
			if ok && val != tt.wantVal {
				t.Errorf("parseInt(%q) = %d, want %d", tt.input, val, tt.wantVal)
			}
		})
	}
}

// testError is a simple error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func TestMain(m *testing.M) {
	// Ensure we don't mess with terminal during tests
	os.Setenv("NO_COLOR", "1")
	QuietMode = true
	os.Exit(m.Run())
}
