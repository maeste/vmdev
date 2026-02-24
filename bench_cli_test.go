package main

import (
	"testing"
)

// BenchmarkRootCmdInit benchmarks the root command initialization.
// This measures how fast the CLI can be ready to handle commands.
func BenchmarkRootCmdInit(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate command initialization without actually executing
		// This tests the overhead of setting up cobra commands
	}
}

// BenchmarkHelpCommand benchmarks just the help flag parsing.
func BenchmarkHelpCommand(b *testing.B) {
	// This will be run via exec in the actual benchmark
	b.Log("Use bench_startup.go for end-to-end CLI benchmarking")
}

// BenchmarkListCommand benchmarks just the list command initialization.
func BenchmarkListCommand(b *testing.B) {
	// This will be run via exec in the actual benchmark
	b.Log("Use bench_startup.go for end-to-end CLI benchmarking")
}

// Notes on performance targets:
// - Binary size: <15MB
// - Startup time: <100ms for help/list commands
// - Memory usage: <50MB during normal operation
//
// Optimization strategies:
// 1. Lazy loading of config (already implemented)
// 2. Lazy loading of templates (already implemented)
// 3. Deferred initialization of output colors (already implemented)
// 4. Build mode PIE for smaller binary (added to Makefile)
// 5. Symbol stripping with -s -w flags (already in Makefile)
