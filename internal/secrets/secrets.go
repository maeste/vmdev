// Package secrets provides secure API key and secret management for VMs.
// Secrets are stored in ~/.vmdev/secrets/ with restrictive permissions (0600).
// This package ensures secrets are never logged or exposed in error messages.
package secrets

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/user/vmdev/pkg/types"
)

// Supported secret names
const (
	// Anthropic API key file name
	SecretAnthropic = "anthropic.key"
	// OpenAI API key file name
	SecretOpenAI = "openai.key"
	// GitHub token file name
	SecretGitHub = "github.token"
	// Generic secret file extension
	SecretFileExt = ""
)

// SecretFileInfo contains metadata about a secret file (without exposing the secret value)
type SecretFileInfo struct {
	// Name is the secret identifier (e.g., "anthropic.key")
	Name string
	// Exists indicates whether the secret file exists
	Exists bool
	// HasPermission indicates whether the secret file has correct permissions
	HasPermission bool
}

// Secrets contains the loaded secrets for a VM
// Values are kept private to prevent accidental exposure
type Secrets struct {
	secrets    map[string]string
	secretsDir string
}

// New creates a new Secrets instance for a given secrets directory
func New(secretsDir string) *Secrets {
	return &Secrets{
		secrets:    make(map[string]string),
		secretsDir: secretsDir,
	}
}

// Load loads secrets from the global secrets directory (~/.vmdev/secrets/)
// and optionally from a per-VM secrets directory (~/.vmdev/secrets/<vmName>/)
func Load(globalConfig *types.GlobalConfig, vmName string) (*Secrets, error) {
	secretsDir := globalConfig.Paths.Secrets
	if secretsDir == "" {
		return &Secrets{
			secrets:    make(map[string]string),
			secretsDir: "",
		}, nil
	}

	s := New(secretsDir)

	// Load global secrets
	if err := s.loadFromDir(secretsDir); err != nil {
		// Return empty secrets if directory doesn't exist - this is not an error
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, fmt.Errorf("loading global secrets: %w", err)
	}

	// Load per-VM secrets if vmName is provided
	if vmName != "" {
		vmSecretsDir := filepath.Join(secretsDir, vmName)
		if err := s.loadFromDir(vmSecretsDir); err != nil {
			// Only return error if it's not a "not found" error
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("loading VM secrets: %w", err)
			}
		}
	}

	return s, nil
}

// loadFromDir loads all secret files from a directory
func (s *Secrets) loadFromDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		// Only read known secret file names
		name := entry.Name()
		if !isValidSecretName(name) {
			continue
		}

		// Read the secret value
		secretPath := filepath.Join(dir, name)
		value, err := os.ReadFile(secretPath)
		if err != nil {
			return fmt.Errorf("reading secret %s: %w", name, err)
		}

		// Verify file permissions
		info, err := os.Stat(secretPath)
		if err != nil {
			return fmt.Errorf("checking permissions for %s: %w", name, err)
		}

		// Check if permissions are restrictive (owner read/write only = 0600)
		perms := info.Mode().Perm()
		if perms&0077 != 0 {
			// Permissions are too open, but still load the secret
			// A warning could be logged here (but we don't expose the secret value)
		}

		// Store the secret (trim whitespace)
		secretValue := strings.TrimSpace(string(value))
		s.secrets[name] = secretValue
	}

	return nil
}

// isValidSecretName checks if a file name is a valid secret name
func isValidSecretName(name string) bool {
	validSecrets := map[string]bool{
		SecretAnthropic: true,
		SecretOpenAI:    true,
		SecretGitHub:    true,
	}
	return validSecrets[name]
}

// Get retrieves a secret value by name
// Returns empty string if the secret doesn't exist (never returns error for missing secrets)
func (s *Secrets) Get(name string) string {
	return s.secrets[name]
}

// Has returns true if a secret exists
func (s *Secrets) Has(name string) bool {
	_, exists := s.secrets[name]
	return exists
}

// GetAnthropic returns the Anthropic API key
func (s *Secrets) GetAnthropic() string {
	return s.secrets[SecretAnthropic]
}

// GetOpenAI returns the OpenAI API key
func (s *Secrets) GetOpenAI() string {
	return s.secrets[SecretOpenAI]
}

// GetGitHub returns the GitHub token
func (s *Secrets) GetGitHub() string {
	return s.secrets[SecretGitHub]
}

// GetAll returns a copy of all secrets as a map
// This is used for injection into Nix configuration
func (s *Secrets) GetAll() map[string]string {
	copyMap := make(map[string]string, len(s.secrets))
	for k, v := range s.secrets {
		copyMap[k] = v
	}
	return copyMap
}

// GetEnvironmentVars returns secrets as environment variables for Nix configuration
// Returns a map of environment variable names to their values
func (s *Secrets) GetEnvironmentVars() map[string]string {
	envVars := make(map[string]string)

	if anthropicKey := s.GetAnthropic(); anthropicKey != "" {
		envVars["ANTHROPIC_API_KEY"] = anthropicKey
	}

	if openaiKey := s.GetOpenAI(); openaiKey != "" {
		envVars["OPENAI_API_KEY"] = openaiKey
	}

	if githubToken := s.GetGitHub(); githubToken != "" {
		envVars["GITHUB_TOKEN"] = githubToken
	}

	return envVars
}

// ListSecretFiles lists available secret files in the secrets directory
// Returns info about each secret without exposing the values
func ListSecretFiles(globalConfig *types.GlobalConfig) ([]SecretFileInfo, error) {
	secretsDir := globalConfig.Paths.Secrets
	if secretsDir == "" {
		return []SecretFileInfo{}, nil
	}

	var infos []SecretFileInfo

	// Check global secrets directory
	globalInfos, err := listSecretFilesInDir(secretsDir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	infos = append(infos, globalInfos...)

	// Check for per-VM secrets directories
	entries, err := os.ReadDir(secretsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return infos, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		vmDir := filepath.Join(secretsDir, entry.Name())
		vmInfos, err := listSecretFilesInDir(vmDir)
		if err != nil {
			continue
		}

		// Prefix with VM name
		for _, info := range vmInfos {
			info.Name = filepath.Join(entry.Name(), info.Name)
			infos = append(infos, info)
		}
	}

	return infos, nil
}

// listSecretFilesInDir lists secret files in a single directory
func listSecretFilesInDir(dir string) ([]SecretFileInfo, error) {
	var infos []SecretFileInfo

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !isValidSecretName(name) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Check permissions (should be 0600)
		hasPermission := info.Mode().Perm()&0077 == 0

		infos = append(infos, SecretFileInfo{
			Name:          name,
			Exists:        true,
			HasPermission: hasPermission,
		})
	}

	return infos, nil
}

// EnsureSecretsDir creates the secrets directory with proper permissions
func EnsureSecretsDir(globalConfig *types.GlobalConfig) error {
	secretsDir := globalConfig.Paths.Secrets
	if secretsDir == "" {
		return nil
	}

	// Create directory with 0700 permissions (drwx------)
	if err := os.MkdirAll(secretsDir, 0700); err != nil {
		return fmt.Errorf("creating secrets directory: %w", err)
	}

	return nil
}

// WriteSecret writes a secret to the secrets directory with proper permissions
// The secret value is written with 0600 permissions (rw-------)
func WriteSecret(globalConfig *types.GlobalConfig, name string, value string, vmName string) error {
	secretsDir := globalConfig.Paths.Secrets
	if secretsDir == "" {
		return fmt.Errorf("secrets directory not configured")
	}

	if !isValidSecretName(name) {
		return fmt.Errorf("invalid secret name: %s", name)
	}

	// Determine the target directory
	targetDir := secretsDir
	if vmName != "" {
		targetDir = filepath.Join(secretsDir, vmName)
	}

	// Create directory with restrictive permissions
	if err := os.MkdirAll(targetDir, 0700); err != nil {
		return fmt.Errorf("creating secrets directory: %w", err)
	}

	// Write the secret with restrictive permissions
	secretPath := filepath.Join(targetDir, name)
	if err := os.WriteFile(secretPath, []byte(value), 0600); err != nil {
		return fmt.Errorf("writing secret: %w", err)
	}

	return nil
}

// DeleteSecret deletes a secret from the secrets directory
func DeleteSecret(globalConfig *types.GlobalConfig, name string, vmName string) error {
	secretsDir := globalConfig.Paths.Secrets
	if secretsDir == "" {
		return fmt.Errorf("secrets directory not configured")
	}

	if !isValidSecretName(name) {
		return fmt.Errorf("invalid secret name: %s", name)
	}

	// Determine the target directory
	targetDir := secretsDir
	if vmName != "" {
		targetDir = filepath.Join(secretsDir, vmName)
	}

	secretPath := filepath.Join(targetDir, name)

	// Check if file exists
	if _, err := os.Stat(secretPath); os.IsNotExist(err) {
		return fmt.Errorf("secret not found: %s", name)
	}

	// Delete the secret
	if err := os.Remove(secretPath); err != nil {
		return fmt.Errorf("deleting secret: %w", err)
	}

	return nil
}

// ValidateSecretPermissions validates that all secret files have correct permissions
func ValidateSecretPermissions(globalConfig *types.GlobalConfig) ([]string, error) {
	secretsDir := globalConfig.Paths.Secrets
	if secretsDir == "" {
		return []string{}, nil
	}

	var warnings []string

	// Walk the secrets directory
	err := filepath.Walk(secretsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			// Check directory permissions
			if info.Mode().Perm()&0077 != 0 {
				warnings = append(warnings, fmt.Sprintf("directory %s has overly permissive permissions: %o", filepath.Base(path), info.Mode().Perm()))
			}
			return nil
		}

		// Only check known secret files
		if !isValidSecretName(filepath.Base(path)) {
			return nil
		}

		// Check file permissions
		if info.Mode().Perm()&0077 != 0 {
			warnings = append(warnings, fmt.Sprintf("secret file %s has overly permissive permissions: %o", filepath.Base(path), info.Mode().Perm()))
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return warnings, nil
}
