package util

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureDir(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		wantErr   bool
		setup     func(t *testing.T, path string)
		cleanup   func(t *testing.T, path string)
	}{
		{
			name:    "creates new directory",
			path:    filepath.Join(t.TempDir(), "newdir"),
			wantErr: false,
		},
		{
			name:    "succeeds for existing directory",
			path:    t.TempDir(),
			wantErr: false,
		},
		{
			name: "creates nested directories",
			path:  filepath.Join(t.TempDir(), "a", "b", "c"),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup(t, tt.path)
			}
			err := EnsureDir(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("EnsureDir() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				info, err := os.Stat(tt.path)
				if err != nil {
					t.Errorf("os.Stat() error = %v", err)
				}
				if !info.IsDir() {
					t.Errorf("Expected directory, got file")
				}
			}
			if tt.cleanup != nil {
				tt.cleanup(t, tt.path)
			}
		})
	}
}

func TestFileExists(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name    string
		path    string
		setup   func(t *testing.T) string
		want    bool
	}{
		{
			name: "returns true for existing file",
			path: filepath.Join(tmpDir, "test.txt"),
			setup: func(t *testing.T) string {
				f, err := os.CreateTemp(tmpDir, "test")
				if err != nil {
					t.Fatalf("Failed to create temp file: %v", err)
				}
				f.Close()
				return f.Name()
			},
			want: true,
		},
		{
			name: "returns false for non-existent file",
			path: filepath.Join(tmpDir, "nonexistent.txt"),
			setup: func(t *testing.T) string {
				return filepath.Join(tmpDir, "nonexistent.txt")
			},
			want: false,
		},
		{
			name: "returns true for existing directory",
			path: tmpDir,
			setup: func(t *testing.T) string {
				return tmpDir
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testPath := tt.setup(t)
			got := FileExists(testPath)
			if got != tt.want {
				t.Errorf("FileExists() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDirExists(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name  string
		path  string
		setup func(t *testing.T) string
		want  bool
	}{
		{
			name: "returns true for existing directory",
			path: tmpDir,
			setup: func(t *testing.T) string {
				return tmpDir
			},
			want: true,
		},
		{
			name: "returns false for non-existent directory",
			path: filepath.Join(tmpDir, "nonexistent"),
			setup: func(t *testing.T) string {
				return filepath.Join(tmpDir, "nonexistent")
			},
			want: false,
		},
		{
			name: "returns false for existing file",
			path: "",
			setup: func(t *testing.T) string {
				f, err := os.CreateTemp(tmpDir, "testfile")
				if err != nil {
					t.Fatalf("Failed to create temp file: %v", err)
				}
				f.Close()
				return f.Name()
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testPath := tt.setup(t)
			got := DirExists(testPath)
			if got != tt.want {
				t.Errorf("DirExists() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExpandPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("Cannot get home directory")
	}

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "returns path as-is without tilde",
			input:   "/absolute/path",
			want:    "/absolute/path",
			wantErr: false,
		},
		{
			name:    "expands tilde to home directory",
			input:   "~/projects",
			want:    filepath.Join(home, "projects"),
			wantErr: false,
		},
		{
			name:    "expands tilde at start",
			input:   "~/",
			want:    home,
			wantErr: false,
		},
		{
			name:    "returns empty string as-is",
			input:   "",
			want:    "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExpandPath(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ExpandPath() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ExpandPath() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExpandPath_WithSubdirectory(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("Cannot get home directory")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "expands nested tilde path",
			input: "~/projects/myapp/src",
			want:  filepath.Join(home, "projects/myapp/src"),
		},
		{
			name:  "expands tilde with hidden directory",
			input: "~/.config/app",
			want:  filepath.Join(home, ".config/app"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExpandPath(tt.input)
			if err != nil {
				t.Errorf("ExpandPath() error = %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("ExpandPath() = %v, want %v", got, tt.want)
			}
		})
	}
}
