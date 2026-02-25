package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Credentials holds API keys and tokens
type Credentials struct {
	AnthropicAPIKey string `json:"anthropic_api_key,omitempty"`
	OpenAIAPIKey    string `json:"openai_api_key,omitempty"`
	GitHubToken     string `json:"github_token,omitempty"`
	AWS_ACCESS_KEY  string `json:"aws_access_key,omitempty"`
	AWS_SECRET_KEY  string `json:"aws_secret_key,omitempty"`
}

// CredentialsDir returns the path to the credentials directory
func CredentialsDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "vmdev", "credentials")
}

// LoadCredentials loads credentials from the credentials directory
func LoadCredentials() (*Credentials, error) {
	credDir := CredentialsDir()

	// Check if credentials directory exists
	if _, err := os.Stat(credDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("credentials directory not found")
	}

	creds := &Credentials{}

	// Load individual credential files
	if data, err := os.ReadFile(filepath.Join(credDir, "anthropic")); err == nil {
		creds.AnthropicAPIKey = string(data)
	}

	if data, err := os.ReadFile(filepath.Join(credDir, "openai")); err == nil {
		creds.OpenAIAPIKey = string(data)
	}

	if data, err := os.ReadFile(filepath.Join(credDir, "github")); err == nil {
		creds.GitHubToken = string(data)
	}

	if data, err := os.ReadFile(filepath.Join(credDir, "aws_access_key")); err == nil {
		creds.AWS_ACCESS_KEY = string(data)
	}

	if data, err := os.ReadFile(filepath.Join(credDir, "aws_secret_key")); err == nil {
		creds.AWS_SECRET_KEY = string(data)
	}

	return creds, nil
}

// EnsureCredentialsDir creates the credentials directory with proper permissions
func EnsureCredentialsDir() error {
	credDir := CredentialsDir()
	return os.MkdirAll(credDir, 0700)
}

// SaveCredential saves a single credential to a file
func SaveCredential(name, value string) error {
	if err := EnsureCredentialsDir(); err != nil {
		return err
	}

	credPath := filepath.Join(CredentialsDir(), name)
	return os.WriteFile(credPath, []byte(value), 0600)
}

// VMCredentials defines which credentials to inject into a VM
type VMCredentials struct {
	AnthropicAPIKey bool `json:"anthropic_api_key"`
	OpenAIAPIKey    bool `json:"openai_api_key"`
	GitHubToken     bool `json:"github_token"`
	AWS             bool `json:"aws"`
}

// DefaultVMCredentials returns default credential mapping
func DefaultVMCredentials() *VMCredentials {
	return &VMCredentials{
		AnthropicAPIKey: true,
		OpenAIAPIKey:    false,
		GitHubToken:     false,
		AWS:             false,
	}
}
