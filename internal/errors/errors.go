package errors

import (
	"fmt"
	"os"
	"os/exec"
	"sync"

	"github.com/user/vmdev/internal/output"
)

// ErrorCode represents categories of errors for better handling
type ErrorCode string

const (
	// ErrCodeVMNotFound - VM not found
	ErrCodeVMNotFound ErrorCode = "VM_NOT_FOUND"
	// ErrCodeVMExists - VM already exists
	ErrCodeVMExists ErrorCode = "VM_EXISTS"
	// ErrCodeConfigInvalid - Configuration is invalid
	ErrCodeConfigInvalid ErrorCode = "CONFIG_INVALID"
	// ErrCodeConfigNotFound - Configuration file not found
	ErrCodeConfigNotFound ErrorCode = "CONFIG_NOT_FOUND"
	// ErrCodeTemplateNotFound - Template not found
	ErrCodeTemplateNotFound ErrorCode = "TEMPLATE_NOT_FOUND"
	// ErrCodeNixNotFound - Nix is not installed
	ErrCodeNixNotFound ErrorCode = "NIX_NOT_FOUND"
	// ErrCodePermission - Permission denied
	ErrCodePermission ErrorCode = "PERMISSION_DENIED"
	// ErrCodeValidation - Validation failed
	ErrCodeValidation ErrorCode = "VALIDATION_ERROR"
	// ErrCodeExecution - Command execution failed
	ErrCodeExecution ErrorCode = "EXECUTION_ERROR"
	// ErrCodeNotRunning - VM is not running
	ErrCodeNotRunning ErrorCode = "NOT_RUNNING"
	// ErrCodeAlreadyRunning - VM is already running
	ErrCodeAlreadyRunning ErrorCode = "ALREADY_RUNNING"
	// ErrCodeCancelled - Operation was cancelled
	ErrCodeCancelled ErrorCode = "CANCELLED"
	// ErrCodeNotImplemented - Feature not yet implemented
	ErrCodeNotImplemented ErrorCode = "NOT_IMPLEMENTED"
	// ErrCodeDiagnosticFailed - Diagnostic check failed
	ErrCodeDiagnosticFailed ErrorCode = "DIAGNOSTIC_FAILED"
)

// Suggestion provides a user-friendly suggestion for fixing an error
type Suggestion struct {
	Message string
	Command string
	URL     string
}

// VMNotFound returns an error for when a VM is not found
func VMNotFound(name string) error {
	return &VMError{
		Code:        ErrCodeVMNotFound,
		Message:     fmt.Sprintf("VM %q not found", name),
		Suggestion:  "Run 'vmdev list' to see available VMs",
		CommandHint: "vmdev list",
	}
}

// VMExists returns an error for when a VM already exists
func VMExists(name string) error {
	return &VMError{
		Code:        ErrCodeVMExists,
		Message:     fmt.Sprintf("VM %q already exists", name),
		Suggestion:  "Choose a different name or delete the existing VM",
		CommandHint: "vmdev delete " + name,
	}
}

// ConfigNotFound returns an error for when config file is not found
func ConfigNotFound(path string) error {
	return &VMError{
		Code:        ErrCodeConfigNotFound,
		Message:     fmt.Sprintf("Config file not found: %s", path),
		Suggestion:  "Check that ~/.vmdev/config.yaml exists and is valid",
		CommandHint: "vmdev doctor",
	}
}

// ConfigInvalid returns an error for when config is invalid
func ConfigInvalid(err error) error {
	return &VMError{
		Code:        ErrCodeConfigInvalid,
		Message:     fmt.Sprintf("Invalid configuration: %v", err),
		Suggestion:  "Check ~/.vmdev/config.yaml for syntax errors",
		CommandHint: "vmdev doctor",
	}
}

// TemplateNotFound returns an error for when a template is not found
func TemplateNotFound(name string) error {
	return &VMError{
		Code:        ErrCodeTemplateNotFound,
		Message:     fmt.Sprintf("Template %q not found", name),
		Suggestion:  "Run 'vmdev template list' to see available templates",
		CommandHint: "vmdev template list",
	}
}

// TemplateCategoryInvalid returns an error for an invalid template category
func TemplateCategoryInvalid(category string) error {
	validCategories := "base, runtimes, ai-providers, zellij-layouts"
	return &VMError{
		Code:        ErrCodeValidation,
		Message:     fmt.Sprintf("Invalid template category %q", category),
		Suggestion:  fmt.Sprintf("Valid categories are: %s", validCategories),
		CommandHint: "vmdev template list",
	}
}

// NixNotFound returns an error when Nix is not installed
func NixNotFound() error {
	return &VMError{
		Code:        ErrCodeNixNotFound,
		Message:     "Nix is not installed",
		Suggestion:  "Install Nix from the official website",
		URL:         "https://nixos.org/download.html",
		CommandHint: "sh <(curl -L https://nixos.org/nix/install)",
	}
}

// NixCommandFailed returns an error when a Nix command fails
func NixCommandFailed(cmd string, err error) error {
	return &VMError{
		Code:       ErrCodeExecution,
		Message:    fmt.Sprintf("Nix command failed: %v", err),
		Suggestion: "Check the error message above for details. Ensure your Nix flake is valid.",
	}
}

// PermissionDenied returns an error for permission issues
func PermissionDenied(path string) error {
	return &VMError{
		Code:       ErrCodePermission,
		Message:    fmt.Sprintf("Permission denied: %s", path),
		Suggestion: "Check file permissions or run with appropriate privileges",
	}
}

// ValidationError returns an error for validation failures
func ValidationError(field, reason string) error {
	return &VMError{
		Code:       ErrCodeValidation,
		Message:    fmt.Sprintf("Validation failed for %s: %s", field, reason),
		Suggestion: "Check the value and try again",
	}
}

// VMNotRunning returns an error when trying to operate on a stopped VM
func VMNotRunning(name string) error {
	return &VMError{
		Code:        ErrCodeNotRunning,
		Message:     fmt.Sprintf("VM %q is not running", name),
		Suggestion:  fmt.Sprintf("Start the VM with 'vmdev start %s'", name),
		CommandHint: "vmdev start " + name,
	}
}

// VMAlreadyRunning returns an error when trying to start an already running VM
func VMAlreadyRunning(name string) error {
	return &VMError{
		Code:        ErrCodeAlreadyRunning,
		Message:     fmt.Sprintf("VM %q is already running", name),
		Suggestion:  fmt.Sprintf("Stop the VM first with 'vmdev stop %s'", name),
		CommandHint: "vmdev stop " + name,
	}
}

// NotImplemented returns an error for unimplemented features
func NotImplemented(feature string) error {
	return &VMError{
		Code:       ErrCodeNotImplemented,
		Message:    fmt.Sprintf("%s is not yet implemented", feature),
		Suggestion: "This feature is coming soon",
	}
}

// Cancelled returns an error when operation is cancelled
func Cancelled() error {
	return &VMError{
		Code:       ErrCodeCancelled,
		Message:    "Operation cancelled",
		Suggestion: "Run the command again if you want to complete the operation",
	}
}

// NewDiagnosticFailed returns an error when diagnostic checks fail
func NewDiagnosticFailed(failedCount int) error {
	return &VMError{
		Code:       ErrCodeDiagnosticFailed,
		Message:    fmt.Sprintf("%d diagnostic check(s) failed", failedCount),
		Suggestion: "Review the failed checks above and fix the issues",
	}
}

// OperationFailed returns a generic error with context
func OperationFailed(operation string, err error) error {
	return &VMError{
		Code:       ErrCodeExecution,
		Message:    fmt.Sprintf("%s failed: %v", operation, err),
		Suggestion: "Check the error message above for details",
	}
}

// WithContext wraps an error with additional context
func WithContext(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", operation, err)
}

// CheckNixInstalled checks if Nix is installed and returns an error if not.
// Uses caching to avoid repeated exec.Command calls.
var (
	nixCheckCache      bool
	nixCheckCacheValid bool
	nixCheckCacheOnce  sync.Once
)

// CheckNixInstalled checks if Nix is installed and returns an error if not
func CheckNixInstalled() error {
	nixCheckCacheOnce.Do(func() {
		cmd := exec.Command("nix", "--version")
		if err := cmd.Run(); err != nil {
			nixCheckCache = false
		} else {
			nixCheckCache = true
		}
		nixCheckCacheValid = true
	})

	if !nixCheckCache {
		return NixNotFound()
	}
	return nil
}

// ResetNixCheckCache resets the Nix installation check cache.
// Useful for testing or when Nix might have been installed after startup.
func ResetNixCheckCache() {
	nixCheckCacheOnce = sync.Once{}
	nixCheckCacheValid = false
}

// VMError is a custom error type with suggestions
type VMError struct {
	Code        ErrorCode
	Message     string
	Suggestion  string
	CommandHint string
	URL         string
}

// Error returns the error message
func (e *VMError) Error() string {
	return e.Message
}

// Unwrap returns the underlying error for wrapping
func (e *VMError) Unwrap() error {
	return nil
}

// FormatError formats the error for display with suggestion
func (e *VMError) FormatError() string {
	msg := output.Error(e.Message)
	if e.Suggestion != "" {
		msg += "\n  Suggestion: " + e.Suggestion
	}
	if e.CommandHint != "" {
		msg += "\n  Run: " + output.Highlight(e.CommandHint)
	}
	if e.URL != "" {
		msg += "\n  See: " + e.URL
	}
	return msg
}

// Print prints the formatted error to stderr
func (e *VMError) Print() {
	output.Errorln(e.Message)
	if e.Suggestion != "" {
		output.Infoln("  Suggestion: " + e.Suggestion)
	}
	if e.CommandHint != "" {
		output.Infoln("  Run: " + output.Highlight(e.CommandHint))
	}
	if e.URL != "" {
		output.Infoln("  See: " + e.URL)
	}
}

// Fatal prints the error and exits with code 1
func (e *VMError) Fatal() {
	e.Print()
	output.Infoln("")
	osExit(1)
}

// Helper to allow testing
var osExit = os.Exit

// WrapOperation wraps an error with operation context
func WrapOperation(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", operation, err)
}

// ValidateVMName validates a VM name and returns an error if invalid
func ValidateVMName(name string) error {
	if name == "" {
		return ValidationError("name", "cannot be empty")
	}
	if len(name) > 32 {
		return ValidationError("name", "must be 32 characters or less")
	}
	// Check for valid characters: alphanumeric and dashes, must start with letter
	for i, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-') {
			return ValidationError("name", "must contain only letters, numbers, and dashes")
		}
		if i == 0 && !(c >= 'a' && c <= 'z') && !(c >= 'A' && c <= 'Z') {
			return ValidationError("name", "must start with a letter")
		}
	}
	return nil
}
