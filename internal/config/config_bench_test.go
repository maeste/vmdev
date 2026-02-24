package config

import (
	"os"
	"testing"
)

// BenchmarkConfigLoad benchmarks the config loading with caching.
func BenchmarkConfigLoad(b *testing.B) {
	// Reset cache before each benchmark
	ResetCache()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Force cache reset on first iteration only
		if i == 0 {
			ResetCache()
		}
		_, _ = Load()
	}
}

// BenchmarkConfigLoadCached benchmarks config loading with warm cache.
func BenchmarkConfigLoadCached(b *testing.B) {
	// Pre-warm the cache
	Load()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Load()
	}
}

// BenchmarkDefaultConfig benchmarks default config creation.
func BenchmarkDefaultConfig(b *testing.B) {
	home, _ := os.UserHomeDir()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = defaultConfig(home)
	}
}

// BenchmarkConfigValidate benchmarks config validation.
func BenchmarkConfigValidate(b *testing.B) {
	home, _ := os.UserHomeDir()
	cfg := defaultConfig(home)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Validate(cfg)
	}
}
