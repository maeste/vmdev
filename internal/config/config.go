package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/spf13/viper"
	"github.com/user/vmdev/pkg/types"
)

// Cached global config - loaded once and reused
var (
	cfgCache  *types.GlobalConfig
	cacheOnce sync.Once
	cacheErr  error
)

// Load reads the global configuration from disk.
// Uses lazy initialization with caching - the config is loaded once
// and reused for subsequent calls.
func Load() (*types.GlobalConfig, error) {
	cacheOnce.Do(func() {
		cfgCache, cacheErr = loadConfig()
	})
	return cfgCache, cacheErr
}

// LoadWithCacheControl forces a fresh load bypassing the cache.
// Useful for testing or when config changes are expected.
func LoadWithCacheControl() (*types.GlobalConfig, error) {
	// Reset the cached config to force a reload
	cfgCache = nil
	cacheErr = nil
	cacheOnce = sync.Once{}

	return Load()
}

// ResetCache clears the cached config.
// Useful for testing.
func ResetCache() {
	cfgCache = nil
	cacheErr = nil
	cacheOnce = sync.Once{}
}

// loadConfig performs the actual config loading logic.
func loadConfig() (*types.GlobalConfig, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("getting home directory: %w", err)
	}

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(filepath.Join(home, ".vmdev"))

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Return default config if no config file exists
			return defaultConfig(home), nil
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg types.GlobalConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	return &cfg, nil
}

// defaultConfig returns the default configuration.
func defaultConfig(home string) *types.GlobalConfig {
	return &types.GlobalConfig{
		Version: "1.0",
		Paths: types.PathsConfig{
			Projects:  filepath.Join(home, "projects"),
			Templates: filepath.Join(home, ".vmdev", "templates"),
			VMs:       filepath.Join(home, ".vmdev", "vms"),
			Secrets:   filepath.Join(home, ".vmdev", "secrets"),
			Skills:    filepath.Join(home, ".vmdev", "skills"),
		},
		Defaults: types.DefaultsConfig{
			BaseTemplate: "nixos",
			VCPUs:        4,
			Memory:       4096,
		},
	}
}

// Save writes the configuration to disk.
func Save(cfg *types.GlobalConfig) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("getting home directory: %w", err)
	}

	configDir := filepath.Join(home, ".vmdev")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	// Create a fresh viper instance to avoid conflicts
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(configDir)

	v.Set("version", cfg.Version)
	v.Set("paths", cfg.Paths)
	v.Set("defaults", cfg.Defaults)

	configPath := filepath.Join(configDir, "config.yaml")
	if err := v.WriteConfigAs(configPath); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	// Invalidate cache after saving
	ResetCache()

	return nil
}

// Validate checks that the configuration is valid.
func Validate(cfg *types.GlobalConfig) error {
	if cfg == nil {
		return fmt.Errorf("configuration is nil")
	}

	// Check version is set
	if cfg.Version == "" {
		return fmt.Errorf("configuration version is required")
	}

	// Validate paths
	if cfg.Paths.Projects == "" {
		return fmt.Errorf("projects path is required")
	}
	if cfg.Paths.Templates == "" {
		return fmt.Errorf("templates path is required")
	}
	if cfg.Paths.VMs == "" {
		return fmt.Errorf("VMs path is required")
	}
	if cfg.Paths.Skills == "" {
		return fmt.Errorf("skills path is required")
	}

	// Validate defaults
	if cfg.Defaults.VCPUs <= 0 {
		return fmt.Errorf("default VCPUs must be positive, got %d", cfg.Defaults.VCPUs)
	}
	if cfg.Defaults.Memory <= 0 {
		return fmt.Errorf("default memory must be positive, got %d", cfg.Defaults.Memory)
	}
	if cfg.Defaults.BaseTemplate == "" {
		return fmt.Errorf("default base template is required")
	}

	return nil
}
