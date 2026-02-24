package output

import (
	"testing"
)

// BenchmarkColorInit benchmarks color initialization (cold).
func BenchmarkColorInit(b *testing.B) {
	// Reset state for cold start benchmark
	ResetColorState()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		initColorFuncs()
	}
}

// BenchmarkColorInitCached benchmarks color initialization (warm - should be instant).
func BenchmarkColorInitCached(b *testing.B) {
	// Pre-initialize
	initColorFuncs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		initColorFuncs()
	}
}

// BenchmarkIsColorEnabled benchmarks color detection (warm).
func BenchmarkIsColorEnabled(b *testing.B) {
	// Pre-initialize
	initColorFuncs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = IsColorEnabled()
	}
}

// BenchmarkIsTerminal benchmarks terminal detection.
func BenchmarkIsTerminal(b *testing.B) {
	initColorFuncs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = IsTerminal()
	}
}

// BenchmarkInfo benchmarks info output.
func BenchmarkInfo(b *testing.B) {
	initColorFuncs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Infof("Creating VM %s...", "test-vm")
	}
}

// BenchmarkSuccess benchmarks success output.
func BenchmarkSuccess(b *testing.B) {
	initColorFuncs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Successf("VM %q created successfully!", "test-vm")
	}
}

// BenchmarkError benchmarks error output.
func BenchmarkError(b *testing.B) {
	initColorFuncs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Errorf("Error: %s", "something went wrong")
	}
}

// BenchmarkWarning benchmarks warning output.
func BenchmarkWarning(b *testing.B) {
	initColorFuncs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Warningf("Warning: %s", "something might be wrong")
	}
}

// BenchmarkHighlight benchmarks highlight output.
func BenchmarkHighlight(b *testing.B) {
	initColorFuncs()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Highlightf("Highlighted: %s", "important text")
	}
}
