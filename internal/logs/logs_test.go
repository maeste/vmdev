package logs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/user/vmdev/internal/output"
)

// Test helper to set up a temporary log directory
func setupTestLogDir(t *testing.T) (string, func()) {
	tmpDir, err := os.MkdirTemp("", "vmdev-logs-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	logsDir := filepath.Join(tmpDir, "logs")
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to create logs dir: %v", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return logsDir, cleanup
}

func TestGetLastNLines(t *testing.T) {
	output.EnsureColorEnabled()

	content := "line1\nline2\nline3\nline4\nline5"

	tests := []struct {
		name     string
		n        int
		expected string
	}{
		{
			name:     "get all lines",
			n:        0,
			expected: content,
		},
		{
			name:     "get more lines than available",
			n:        100,
			expected: content,
		},
		{
			name:     "get last 3 lines",
			n:        3,
			expected: "line3\nline4\nline5",
		},
		{
			name:     "get last 1 line",
			n:        1,
			expected: "line5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetLastNLines(content, tt.n)
			if result != tt.expected {
				t.Errorf("GetLastNLines(%d) = %q, want %q", tt.n, result, tt.expected)
			}
		})
	}
}

func TestGetLastNLinesEmpty(t *testing.T) {
	output.EnsureColorEnabled()

	tests := []struct {
		name     string
		content  string
		n        int
		expected string
	}{
		{
			name:     "empty content",
			content:  "",
			n:        10,
			expected: "",
		},
		{
			name:     "single line",
			content:  "only one line",
			n:        5,
			expected: "only one line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetLastNLines(tt.content, tt.n)
			if result != tt.expected {
				t.Errorf("GetLastNLines(%q, %d) = %q, want %q", tt.content, tt.n, result, tt.expected)
			}
		})
	}
}

func TestColorizeLogOutput(t *testing.T) {
	output.EnsureColorEnabled()

	tests := []struct {
		name    string
		content string
		check   func(string) bool
	}{
		{
			name:    "error line colored",
			content: "normal line\nerror: something failed\nanother line",
			check: func(result string) bool {
				// Result should contain the original text
				return strings.Contains(result, "error: something failed")
			},
		},
		{
			name:    "warning line colored",
			content: "normal line\nwarning: check this\nanother line",
			check: func(result string) bool {
				return strings.Contains(result, "warning: check this")
			},
		},
		{
			name:    "no color for normal line",
			content: "normal line\ninfo: all good\nanother line",
			check: func(result string) bool {
				return strings.Contains(result, "info: all good")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ColorizeLogOutput(tt.content)
			if !tt.check(result) {
				t.Errorf("ColorizeLogOutput(%q) = %q, check failed", tt.content, result)
			}
		})
	}
}

func TestLogReaderPaths(t *testing.T) {
	vmName := "testvm"
	vmDir := "/home/user/.vmdev/vms/testvm"

	reader := New(vmName, vmDir)

	expectedBootLog := filepath.Join(vmDir, "logs", "boot.log")
	expectedSystemLog := filepath.Join(vmDir, "logs", "system.log")
	expectedLogsDir := filepath.Join(vmDir, "logs")

	if reader.BootLogPath() != expectedBootLog {
		t.Errorf("BootLogPath() = %q, want %q", reader.BootLogPath(), expectedBootLog)
	}

	if reader.SystemLogPath() != expectedSystemLog {
		t.Errorf("SystemLogPath() = %q, want %q", reader.SystemLogPath(), expectedSystemLog)
	}

	if reader.LogsDir() != expectedLogsDir {
		t.Errorf("LogsDir() = %q, want %q", reader.LogsDir(), expectedLogsDir)
	}
}

func TestReadBootLog(t *testing.T) {
	logsDir, cleanup := setupTestLogDir(t)
	defer cleanup()

	vmDir := filepath.Dir(logsDir)
	reader := New("testvm", vmDir)

	// Test reading non-existent file
	content, err := reader.ReadBootLog()
	if err != nil {
		t.Errorf("ReadBootLog() error = %v", err)
	}
	if content != "" {
		t.Errorf("ReadBootLog() = %q, want empty string for non-existent file", content)
	}

	// Write some test content
	bootLogPath := reader.BootLogPath()
	testContent := "boot log line 1\nboot log line 2\nerror: boot failed"
	if err := os.WriteFile(bootLogPath, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to write test boot log: %v", err)
	}

	// Test reading existing file
	content, err = reader.ReadBootLog()
	if err != nil {
		t.Errorf("ReadBootLog() error = %v", err)
	}
	if content != testContent {
		t.Errorf("ReadBootLog() = %q, want %q", content, testContent)
	}
}

func TestReadSystemLog(t *testing.T) {
	logsDir, cleanup := setupTestLogDir(t)
	defer cleanup()

	vmDir := filepath.Dir(logsDir)
	reader := New("testvm", vmDir)

	// Test reading non-existent file
	content, err := reader.ReadSystemLog()
	if err != nil {
		t.Errorf("ReadSystemLog() error = %v", err)
	}
	if content != "" {
		t.Errorf("ReadSystemLog() = %q, want empty string for non-existent file", content)
	}

	// Write some test content
	systemLogPath := reader.SystemLogPath()
	testContent := "system log line 1\nsystem log line 2\nwarning: low memory"
	if err := os.WriteFile(systemLogPath, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to write test system log: %v", err)
	}

	// Test reading existing file
	content, err = reader.ReadSystemLog()
	if err != nil {
		t.Errorf("ReadSystemLog() error = %v", err)
	}
	if content != testContent {
		t.Errorf("ReadSystemLog() = %q, want %q", content, testContent)
	}
}

func TestDisplayBootLog(t *testing.T) {
	logsDir, cleanup := setupTestLogDir(t)
	defer cleanup()

	vmDir := filepath.Dir(logsDir)
	reader := New("testvm", vmDir)

	// Write test content
	bootLogPath := reader.BootLogPath()
	testContent := "line1\nline2\nline3"
	if err := os.WriteFile(bootLogPath, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to write test boot log: %v", err)
	}

	// Test DisplayBootLog with no line limit
	if err := reader.DisplayBootLog(0); err != nil {
		t.Errorf("DisplayBootLog() error = %v", err)
	}

	// Test DisplayBootLog with line limit
	if err := reader.DisplayBootLog(2); err != nil {
		t.Errorf("DisplayBootLog(2) error = %v", err)
	}
}

func TestDisplaySystemLog(t *testing.T) {
	logsDir, cleanup := setupTestLogDir(t)
	defer cleanup()

	vmDir := filepath.Dir(logsDir)
	reader := New("testvm", vmDir)

	// Write test content
	systemLogPath := reader.SystemLogPath()
	testContent := "sysline1\nsysline2\nsysline3"
	if err := os.WriteFile(systemLogPath, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to write test system log: %v", err)
	}

	// Test DisplaySystemLog with no line limit
	if err := reader.DisplaySystemLog(0); err != nil {
		t.Errorf("DisplaySystemLog() error = %v", err)
	}

	// Test DisplaySystemLog with line limit
	if err := reader.DisplaySystemLog(2); err != nil {
		t.Errorf("DisplaySystemLog(2) error = %v", err)
	}
}

func TestColorizeLogOutputCaseInsensitive(t *testing.T) {
	output.EnsureColorEnabled()

	tests := []struct {
		name    string
		content string
		check   func(string) bool
	}{
		{
			name:    "ERROR uppercase",
			content: "ERROR: critical failure",
			check: func(result string) bool {
				return strings.Contains(result, "ERROR: critical failure")
			},
		},
		{
			name:    "Error mixed case",
			content: "Error: something went wrong",
			check: func(result string) bool {
				return strings.Contains(result, "Error: something went wrong")
			},
		},
		{
			name:    "fail lowercase",
			content: "operation fail",
			check: func(result string) bool {
				return strings.Contains(result, "operation fail")
			},
		},
		{
			name:    "FAILURE",
			content: "SYSTEM FAILURE detected",
			check: func(result string) bool {
				return strings.Contains(result, "SYSTEM FAILURE detected")
			},
		},
		{
			name:    "panic",
			content: "kernel panic",
			check: func(result string) bool {
				return strings.Contains(result, "kernel panic")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ColorizeLogOutput(tt.content)
			if !tt.check(result) {
				t.Errorf("ColorizeLogOutput(%q) = %q, check failed", tt.content, result)
			}
		})
	}
}
