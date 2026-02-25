package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
)

// FindAvailablePort finds an available port starting from the given port
func FindAvailablePort(startPort int) (int, error) {
	for port := startPort; port < startPort+100; port++ {
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err == nil {
			ln.Close()
			return port, nil
		}
	}
	return 0, fmt.Errorf("no available ports found in range %d-%d", startPort, startPort+100)
}

// VMDir returns the path to the VM directory
func VMDir(name string) string {
	return filepath.Join("vms", name)
}

// EnsureVMDir ensures the VM directory exists
func EnsureVMDir(name string) (string, error) {
	dir := VMDir(name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create VM directory: %w", err)
	}
	return dir, nil
}

// VMExists checks if a VM with the given name already exists
func VMExists(name string) bool {
	dir := VMDir(name)
	_, err := os.Stat(dir)
	return err == nil
}
