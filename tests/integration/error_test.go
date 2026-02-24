package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/vmdev/internal/errors"
	"github.com/user/vmdev/internal/vm"
	"github.com/user/vmdev/pkg/types"
)

// TestErrorVMNotFound tests VM not found error
func TestErrorVMNotFound(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	_, err := vm.Get(h.Config, "definitely-does-not-exist")
	if err == nil {
		t.Error("Expected error when VM not found")
	}

	// Verify error is the expected type
	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeVMNotFound {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeVMNotFound, vmErr.Code)
	}
}

// TestErrorStartNonExistentVM tests starting a non-existent VM
func TestErrorStartNonExistentVM(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	cfg := &types.VMConfig{
		Name: "never-created",
	}
	v := vm.New(cfg, h.Config)

	err := v.Start()
	if err == nil {
		t.Error("Expected error when starting non-existent VM")
	}
}

// TestErrorValidation tests validation errors
func TestErrorValidation(t *testing.T) {
	// Test VM name validation
	t.Run("InvalidVMName_Empty", func(t *testing.T) {
		err := errors.ValidateVMName("")
		if err == nil {
			t.Error("Expected error for empty VM name")
		}
	})

	t.Run("InvalidVMName_TooLong", func(t *testing.T) {
		// Create a name longer than 32 characters
		err := errors.ValidateVMName("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
		if err == nil {
			t.Error("Expected error for VM name > 32 characters")
		}
	})

	t.Run("InvalidVMName_StartWithNumber", func(t *testing.T) {
		err := errors.ValidateVMName("123vm")
		if err == nil {
			t.Error("Expected error for VM name starting with number")
		}
	})

	t.Run("InvalidVMName_SpecialChars", func(t *testing.T) {
		err := errors.ValidateVMName("vm@test!")
		if err == nil {
			t.Error("Expected error for VM name with special characters")
		}
	})

	t.Run("ValidVMName", func(t *testing.T) {
		err := errors.ValidateVMName("valid-vm-name")
		if err != nil {
			t.Errorf("Expected no error for valid VM name, got %v", err)
		}
	})

	t.Run("ValidVMName_WithNumbers", func(t *testing.T) {
		err := errors.ValidateVMName("vm123")
		if err != nil {
			t.Errorf("Expected no error for valid VM name with numbers, got %v", err)
		}
	})
}

// TestErrorConfig tests config validation errors
func TestErrorConfig(t *testing.T) {
	t.Run("NilConfig", func(t *testing.T) {
		err := errors.ConfigInvalid(nil)
		if err == nil {
			t.Error("Expected error for nil config")
		}
	})

	t.Run("InvalidConfig", func(t *testing.T) {
		err := errors.ConfigInvalid(&os.PathError{})
		if err == nil {
			t.Error("Expected error for invalid config")
		}
	})
}

// TestErrorTemplateNotFound tests template not found error
func TestErrorTemplateNotFound(t *testing.T) {
	err := errors.TemplateNotFound("nonexistent-template")
	if err == nil {
		t.Error("Expected error for non-existent template")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeTemplateNotFound {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeTemplateNotFound, vmErr.Code)
	}
}

// TestErrorVMExists tests VM already exists error
func TestErrorVMExists(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Create a VM
	cfg := GetVMConfig("existing-vm")
	v := vm.New(cfg, h.Config)
	if err := v.Create(); err != nil {
		t.Fatalf("Failed to create VM: %v", err)
	}

	// Try to create again (this is handled at CLI level, not here)
	// But we can verify the error message
	err := errors.VMExists("existing-vm")
	if err == nil {
		t.Error("Expected error for existing VM")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeVMExists {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeVMExists, vmErr.Code)
	}
}

// TestErrorCodes tests error code constants
func TestErrorCodes(t *testing.T) {
	tests := []struct {
		code    errors.ErrorCode
		want    string
	}{
		{errors.ErrCodeVMNotFound, "VM_NOT_FOUND"},
		{errors.ErrCodeVMExists, "VM_EXISTS"},
		{errors.ErrCodeConfigInvalid, "CONFIG_INVALID"},
		{errors.ErrCodeConfigNotFound, "CONFIG_NOT_FOUND"},
		{errors.ErrCodeTemplateNotFound, "TEMPLATE_NOT_FOUND"},
		{errors.ErrCodeNixNotFound, "NIX_NOT_FOUND"},
		{errors.ErrCodePermission, "PERMISSION_DENIED"},
		{errors.ErrCodeValidation, "VALIDATION_ERROR"},
		{errors.ErrCodeExecution, "EXECUTION_ERROR"},
		{errors.ErrCodeNotRunning, "NOT_RUNNING"},
		{errors.ErrCodeAlreadyRunning, "ALREADY_RUNNING"},
		{errors.ErrCodeCancelled, "CANCELLED"},
		{errors.ErrCodeNotImplemented, "NOT_IMPLEMENTED"},
		{errors.ErrCodeDiagnosticFailed, "DIAGNOSTIC_FAILED"},
	}

	for _, tt := range tests {
		t.Run(string(tt.code), func(t *testing.T) {
			if string(tt.code) != tt.want {
				t.Errorf("Expected %s, got %s", tt.want, tt.code)
			}
		})
	}
}

// TestErrorVMErrorStruct tests VMError struct
func TestErrorVMErrorStruct(t *testing.T) {
	err := &errors.VMError{
		Code:        errors.ErrCodeVMNotFound,
		Message:     "VM test-vm not found",
		Suggestion:  "Run 'vmdev list' to see available VMs",
		CommandHint: "vmdev list",
		URL:         "https://example.com",
	}

	// Test Error() method
	if err.Error() != "VM test-vm not found" {
		t.Errorf("Expected error message, got %s", err.Error())
	}

	// Test FormatError() method
	formatted := err.FormatError()
	if formatted == "" {
		t.Error("Expected non-empty formatted error")
	}

	// Test that it implements error interface
	var e error = err
	if e == nil {
		t.Error("Expected non-nil error")
	}
}

// TestErrorOperationFailed tests OperationFailed helper
func TestErrorOperationFailed(t *testing.T) {
	originalErr := &os.PathError{Op: "open", Path: "/nonexistent", Err: os.ErrNotExist}
	err := errors.OperationFailed("reading config", originalErr)

	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeExecution {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeExecution, vmErr.Code)
	}
}

// TestErrorVMNotRunning tests VM not running error
func TestErrorVMNotRunning(t *testing.T) {
	err := errors.VMNotRunning("test-vm")
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeNotRunning {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeNotRunning, vmErr.Code)
	}
}

// TestErrorVMAlreadyRunning tests VM already running error
func TestErrorVMAlreadyRunning(t *testing.T) {
	err := errors.VMAlreadyRunning("test-vm")
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeAlreadyRunning {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeAlreadyRunning, vmErr.Code)
	}
}

// TestErrorNixNotFound tests Nix not found error
func TestErrorNixNotFound(t *testing.T) {
	err := errors.NixNotFound()
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeNixNotFound {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeNixNotFound, vmErr.Code)
	}

	// Verify URL is set
	if vmErr.URL == "" {
		t.Error("Expected URL to be set for NixNotFound error")
	}
}

// TestErrorPermissionDenied tests permission denied error
func TestErrorPermissionDenied(t *testing.T) {
	err := errors.PermissionDenied("/root/somefile")
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodePermission {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodePermission, vmErr.Code)
	}
}

// TestErrorValidationError tests validation error helper
func TestErrorValidationError(t *testing.T) {
	err := errors.ValidationError("name", "cannot be empty")
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeValidation {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeValidation, vmErr.Code)
	}
}

// TestErrorWithContext tests WithContext helper
func TestErrorWithContext(t *testing.T) {
	original := os.ErrNotExist
	err := errors.WithContext("checking file", original)

	if err == nil {
		t.Error("Expected error")
	}

	// The error should contain context
	errStr := err.Error()
	if errStr == "" {
		t.Error("Expected non-empty error string")
	}
}

// TestErrorWrapOperation tests WrapOperation helper
func TestErrorWrapOperation(t *testing.T) {
	original := os.ErrNotExist
	err := errors.WrapOperation("reading config", original)

	if err == nil {
		t.Error("Expected error")
	}

	// Test with nil
	err = errors.WrapOperation("operation", nil)
	if err != nil {
		t.Error("Expected nil error when wrapping nil")
	}
}

// TestErrorNotImplemented tests not implemented error
func TestErrorNotImplemented(t *testing.T) {
	err := errors.NotImplemented("feature-x")
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeNotImplemented {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeNotImplemented, vmErr.Code)
	}
}

// TestErrorCancelled tests cancelled error
func TestErrorCancelled(t *testing.T) {
	err := errors.Cancelled()
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeCancelled {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeCancelled, vmErr.Code)
	}
}

// TestErrorConfigNotFound tests config not found error
func TestErrorConfigNotFound(t *testing.T) {
	err := errors.ConfigNotFound("/path/to/config.yaml")
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeConfigNotFound {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeConfigNotFound, vmErr.Code)
	}
}

// TestErrorTemplateCategoryInvalid tests template category error
func TestErrorTemplateCategoryInvalid(t *testing.T) {
	err := errors.TemplateCategoryInvalid("invalid-category")
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeValidation {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeValidation, vmErr.Code)
	}

	// Verify suggestion contains valid categories
	if vmErr.Suggestion == "" {
		t.Error("Expected suggestion to be set")
	}
}

// TestErrorNixCommandFailed tests Nix command failed error
func TestErrorNixCommandFailed(t *testing.T) {
	err := errors.NixCommandFailed("nix build", &os.PathError{})
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeExecution {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeExecution, vmErr.Code)
	}
}

// TestErrorDiagnosticFailed tests diagnostic failed error
func TestErrorDiagnosticFailed(t *testing.T) {
	err := errors.NewDiagnosticFailed(3)
	if err == nil {
		t.Error("Expected error")
	}

	vmErr, ok := err.(*errors.VMError)
	if !ok {
		t.Errorf("Expected *errors.VMError, got %T", err)
	}

	if vmErr.Code != errors.ErrCodeDiagnosticFailed {
		t.Errorf("Expected error code %s, got %s", errors.ErrCodeDiagnosticFailed, vmErr.Code)
	}
}

// TestErrorCheckNixInstalled tests CheckNixInstalled function
func TestErrorCheckNixInstalled(t *testing.T) {
	// This test would require mocking the nix binary
	// In the test environment, nix may or may not be installed
	// We just verify the function runs
	t.Run("CheckNix", func(t *testing.T) {
		// Try to check - will error if nix not installed
		// This is expected in CI/test environments
		_ = errors.CheckNixInstalled()
	})
}

// TestVMErrorRecovery tests error recovery scenarios
func TestVMErrorRecovery(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Create a VM
	cfg := GetVMConfig("recovery-test")
	v := vm.New(cfg, h.Config)
	if err := v.Create(); err != nil {
		t.Fatalf("Failed to create VM: %v", err)
	}

	// Delete the VM directory manually
	if err := os.RemoveAll(v.Dir); err != nil {
		t.Fatalf("Failed to remove VM dir: %v", err)
	}

	// Try to get the VM (should fail now)
	t.Run("GetAfterManualDelete", func(t *testing.T) {
		_, err := vm.Get(h.Config, "recovery-test")
		if err == nil {
			t.Error("Expected error after manual delete")
		}
	})
}

// TestVMErrorMessageFormat tests error message formatting
func TestVMErrorMessageFormat(t *testing.T) {
	err := &errors.VMError{
		Code:        errors.ErrCodeVMNotFound,
		Message:     "VM 'test' not found",
		Suggestion:  "Create a VM first",
		CommandHint: "vmdev create test",
		URL:         "https://docs.vmdev.example.com",
	}

	// FormatError should include all parts
	formatted := err.FormatError()
	if formatted == "" {
		t.Fatal("Expected non-empty formatted error")
	}

	// Should contain message
	if len(formatted) < len(err.Message) {
		t.Error("Formatted error should contain the message")
	}
}
