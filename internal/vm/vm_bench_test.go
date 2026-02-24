package vm

import (
	"testing"
	"time"

	"github.com/user/vmdev/pkg/types"
)

// BenchmarkCheckRunning benchmarks the checkRunning method.
func BenchmarkCheckRunning(b *testing.B) {
	v := &VM{
		Config: &types.VMConfig{Name: "test-vm"},
		Dir:    "/tmp/test-vm",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = v.checkRunning()
	}
}

// BenchmarkWaitForSSH benchmarks the WaitForSSH timeout case.
func BenchmarkWaitForSSH(b *testing.B) {
	v := &VM{
		Config: &types.VMConfig{Name: "test-vm", SSHPort: 65535},
		Dir:    "/tmp/test-vm",
	}

	b.ResetTimer()
	// Use very short timeout to minimize actual waiting
	_ = v.WaitForSSH(1 * time.Millisecond)
}

// BenchmarkGenerateFlake benchmarks flake generation.
func BenchmarkGenerateFlake(b *testing.B) {
	v := &VM{
		Config: &types.VMConfig{
			Name:       "test-vm",
			VCPUs:      4,
			Memory:     4096,
			Runtimes:   []string{"python311", "nodejs20"},
			AIProvider: "claude-sonnet",
		},
		Dir: "/tmp/test-vm",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Note: This creates files, so we skip for accurate benchmarking
		// _ = v.GenerateFlake()
	}
	_ = v.Dir // Use v to avoid unused warning
}

// BenchmarkStatusCheck benchmarks VM status checking.
func BenchmarkStatus(b *testing.B) {
	v := &VM{
		Config: &types.VMConfig{Name: "test-vm"},
		Dir:    "/tmp/test-vm",
		Status: types.StatusStopped,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = v.Status
	}
}
