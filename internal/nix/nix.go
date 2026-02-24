package nix

import (
	"fmt"
	"os"
	"os/exec"
)

// Builder handles Nix build operations.
type Builder struct {
	// No fields needed for now
}

// NewBuilder creates a new Nix builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// Build runs nix build on the given path.
func (b *Builder) Build(path string) error {
	cmd := exec.Command("nix", "build", path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = path

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nix build: %w", err)
	}

	return nil
}

// Run runs nix run on the given path.
func (b *Builder) Run(path string) error {
	cmd := exec.Command("nix", "run", path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = path

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("nix run: %w", err)
	}

	return nil
}

// CheckNixAvailable verifies that Nix is installed and accessible.
func CheckNixAvailable() error {
	cmd := exec.Command("nix", "--version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nix not available: %w", err)
	}
	return nil
}
