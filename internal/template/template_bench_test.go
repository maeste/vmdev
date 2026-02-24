package template

import (
	"sync"
	"testing"

	"github.com/user/vmdev/pkg/types"
)

// BenchmarkManagerDiscover benchmarks template discovery.
func BenchmarkManagerDiscover(b *testing.B) {
	m := NewManager("/tmp/nonexistent")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Reset cache to test cold discovery
		m.templatesOnce = sync.Once{}
		m.templates = nil
		_, _ = m.Discover()
	}
}

// BenchmarkManagerDiscoverCached benchmarks template discovery with warm cache.
func BenchmarkManagerDiscoverCached(b *testing.B) {
	m := NewManager("/tmp/nonexistent")

	// Pre-warm the cache
	_, _ = m.Discover()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = m.Discover()
	}
}

// BenchmarkManagerLoad benchmarks single template load.
func BenchmarkManagerLoad(b *testing.B) {
	m := NewManager("/tmp/nonexistent")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Reset cache on first iteration
		if i == 0 {
			m.templateCacheMutex.Lock()
			m.templateCache = make(map[string]*types.Template)
			m.templateCacheMutex.Unlock()
		}
		_, _ = m.Load("base/nixos")
	}
}

// BenchmarkManagerLoadCached benchmarks single template load with warm cache.
func BenchmarkManagerLoadCached(b *testing.B) {
	m := NewManager("/tmp/nonexistent")

	// Pre-warm the cache
	_, _ = m.Load("base/nixos")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = m.Load("base/nixos")
	}
}

// BenchmarkManagerNew benchmarks manager creation.
func BenchmarkManagerNew(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewManager("/tmp/nonexistent")
	}
}
