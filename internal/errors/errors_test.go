package errors

import (
	"errors"
	"testing"
)

func TestVMNotFound(t *testing.T) {
	err := VMNotFound("myvm")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeVMNotFound {
		t.Errorf("expected ErrCodeVMNotFound, got %s", vmErr.Code)
	}

	if vmErr.Message != `VM "myvm" not found` {
		t.Errorf("unexpected message: %s", vmErr.Message)
	}

	if vmErr.Suggestion == "" {
		t.Error("expected suggestion")
	}
}

func TestVMExists(t *testing.T) {
	err := VMExists("myvm")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeVMExists {
		t.Errorf("expected ErrCodeVMExists, got %s", vmErr.Code)
	}

	if vmErr.CommandHint != "vmdev delete myvm" {
		t.Errorf("unexpected command hint: %s", vmErr.CommandHint)
	}
}

func TestConfigNotFound(t *testing.T) {
	err := ConfigNotFound("/path/to/config.yaml")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeConfigNotFound {
		t.Errorf("expected ErrCodeConfigNotFound, got %s", vmErr.Code)
	}
}

func TestTemplateNotFound(t *testing.T) {
	err := TemplateNotFound("nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeTemplateNotFound {
		t.Errorf("expected ErrCodeTemplateNotFound, got %s", vmErr.Code)
	}

	if vmErr.CommandHint != "vmdev template list" {
		t.Errorf("unexpected command hint: %s", vmErr.CommandHint)
	}
}

func TestNixNotFound(t *testing.T) {
	err := NixNotFound()
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeNixNotFound {
		t.Errorf("expected ErrCodeNixNotFound, got %s", vmErr.Code)
	}

	if vmErr.URL != "https://nixos.org/download.html" {
		t.Errorf("unexpected URL: %s", vmErr.URL)
	}
}

func TestVMNotRunning(t *testing.T) {
	err := VMNotRunning("myvm")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeNotRunning {
		t.Errorf("expected ErrCodeNotRunning, got %s", vmErr.Code)
	}

	if vmErr.CommandHint != "vmdev start myvm" {
		t.Errorf("unexpected command hint: %s", vmErr.CommandHint)
	}
}

func TestVMAlreadyRunning(t *testing.T) {
	err := VMAlreadyRunning("myvm")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeAlreadyRunning {
		t.Errorf("expected ErrCodeAlreadyRunning, got %s", vmErr.Code)
	}
}

func TestValidationError(t *testing.T) {
	err := ValidationError("name", "too long")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeValidation {
		t.Errorf("expected ErrCodeValidation, got %s", vmErr.Code)
	}

	if vmErr.Message != "Validation failed for name: too long" {
		t.Errorf("unexpected message: %s", vmErr.Message)
	}
}

func TestNotImplemented(t *testing.T) {
	err := NotImplemented("doctor command")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeNotImplemented {
		t.Errorf("expected ErrCodeNotImplemented, got %s", vmErr.Code)
	}
}

func TestCancelled(t *testing.T) {
	err := Cancelled()
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeCancelled {
		t.Errorf("expected ErrCodeCancelled, got %s", vmErr.Code)
	}
}

func TestOperationFailed(t *testing.T) {
	innerErr := errors.New("connection refused")
	err := OperationFailed("Connecting to VM", innerErr)
	if err == nil {
		t.Fatal("expected error")
	}

	if err.Error() != "Connecting to VM failed: connection refused" {
		t.Errorf("unexpected error message: %s", err.Error())
	}
}

func TestWithContext(t *testing.T) {
	innerErr := errors.New("file not found")
	err := WithContext("reading config", innerErr)
	if err == nil {
		t.Fatal("expected error")
	}

	if err.Error() != "reading config: file not found" {
		t.Errorf("unexpected error message: %s", err.Error())
	}

	// Test with nil error
	err = WithContext("reading config", nil)
	if err != nil {
		t.Error("expected nil error")
	}
}

func TestValidateVMName(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
		errMsg  string
	}{
		{"valid-vm", false, ""},
		{"myvm", false, ""},
		{"VM123", false, ""},
		{"", true, "Validation failed for name: cannot be empty"},
		{"a", false, ""},
		{"a" + string(make([]byte, 32)), true, "Validation failed for name: must be 32 characters or less"},
		{"123vm", true, "Validation failed for name: must start with a letter"},
		{"my_vm", true, "Validation failed for name: must contain only letters, numbers, and dashes"},
		{"my.vm", true, "Validation failed for name: must contain only letters, numbers, and dashes"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateVMName(tt.name)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for %q", tt.name)
					return
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("expected %q, got %q", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error for %q: %v", tt.name, err)
				}
			}
		})
	}
}

func TestTemplateCategoryInvalid(t *testing.T) {
	err := TemplateCategoryInvalid("invalid")
	if err == nil {
		t.Fatal("expected error")
	}

	vmErr := &VMError{}
	if !errors.As(err, &vmErr) {
		t.Fatal("expected VMError")
	}

	if vmErr.Code != ErrCodeValidation {
		t.Errorf("expected ErrCodeValidation, got %s", vmErr.Code)
	}
}

func TestCheckNixInstalled(t *testing.T) {
	// This test will fail if Nix is not installed
	// In CI environments, we might want to skip this
	err := CheckNixInstalled()
	// We don't assert on the result since it depends on the environment
	// Just verify it returns an error of the right type when Nix is missing
	if err != nil {
		var vmErr *VMError
		if errors.As(err, &vmErr) {
			if vmErr.Code != ErrCodeNixNotFound {
				t.Errorf("expected ErrCodeNixNotFound, got %s", vmErr.Code)
			}
		}
	}
}
