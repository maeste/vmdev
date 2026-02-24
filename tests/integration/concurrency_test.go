package integration

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/user/vmdev/internal/vm"
	"github.com/user/vmdev/pkg/types"
)

// TestConcurrentVMOperations tests concurrent VM operations
func TestConcurrentVMOperations(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Create multiple VMs concurrently
	numVMs := 10
	var wg sync.WaitGroup
	errChan := make(chan error, numVMs)

	t.Run("ConcurrentCreate", func(t *testing.T) {
		for i := 0; i < numVMs; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()

				cfg := &types.VMConfig{
					Name:   "concurrent-vm-" + string(rune('0'+idx)),
					Base:   "nixos",
					VCPUs:  4,
					Memory: 4096,
				}

				v := vm.New(cfg, h.Config)
				if err := v.Create(); err != nil {
					errChan <- err
				}
			}(i)
		}

		wg.Wait()
		close(errChan)

		// Check for errors
		for err := range errChan {
			if err != nil {
				t.Errorf("Concurrent create error: %v", err)
			}
		}
	})

	// List VMs concurrently
	t.Run("ConcurrentList", func(t *testing.T) {
		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()

				_, err := vm.List(h.Config)
				if err != nil {
					errChan <- err
				}
			}()
		}

		wg.Wait()

		// Check for errors (chan may have new errors)
		for err := range errChan {
			if err != nil {
				t.Errorf("Concurrent list error: %v", err)
			}
		}
	})
}

// TestConcurrentSameVMOperations tests operations on the same VM concurrently
func TestConcurrentSameVMOperations(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Setup mock nix binaries
	binDir := filepath.Join(h.TempDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatalf("Failed to create bin dir: %v", err)
	}
	SetupMockNixBinaries(t, binDir)

	// Add binDir to PATH
	os.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
	defer os.Unsetenv("PATH")

	// Create a VM first
	cfg := GetVMConfig("same-vm-test")
	v := vm.New(cfg, h.Config)
	if err := v.Create(); err != nil {
		t.Fatalf("Failed to create VM: %v", err)
	}

	var wg sync.WaitGroup
	errChan := make(chan error, 10)

	// Try to start the same VM concurrently
	t.Run("ConcurrentStart", func(t *testing.T) {
		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()

				// Get fresh VM instance
				v, err := vm.Get(h.Config, "same-vm-test")
				if err != nil {
					errChan <- err
					return
				}

				if err := v.Start(); err != nil {
					errChan <- err
				}
			}()
		}

		wg.Wait()
		close(errChan)

		// Check for errors
		for err := range errChan {
			if err != nil {
				t.Logf("Concurrent start error (may be expected): %v", err)
			}
		}
	})

	// Try to stop the same VM concurrently
	t.Run("ConcurrentStop", func(t *testing.T) {
		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()

				// Get fresh VM instance
				v, err := vm.Get(h.Config, "same-vm-test")
				if err != nil {
					errChan <- err
					return
				}

				if err := v.Stop(false); err != nil {
					errChan <- err
				}
			}()
		}

		wg.Wait()
		close(errChan)

		// Check for errors
		for err := range errChan {
			if err != nil {
				t.Logf("Concurrent stop error (may be expected): %v", err)
			}
		}
	})
}

// TestConcurrentCreateAndDelete tests concurrent create and delete operations
func TestConcurrentCreateAndDelete(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	var wg sync.WaitGroup
	errChan := make(chan error, 20)

	// Alternate create and delete
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			name := "create-delete-vm-" + string(rune('0'+idx%10))

			// Create
			cfg := &types.VMConfig{
				Name:   name,
				Base:   "nixos",
				VCPUs:  4,
				Memory: 4096,
			}

			v := vm.New(cfg, h.Config)
			if err := v.Create(); err != nil {
				errChan <- err
				return
			}

			// Delete
			if err := v.Delete(); err != nil {
				errChan <- err
			}
		}(i)
	}

	wg.Wait()
	close(errChan)

	// Check for errors
	for err := range errChan {
		if err != nil {
			t.Errorf("Concurrent create/delete error: %v", err)
		}
	}
}

// TestConcurrentGetAndModify tests concurrent get and modify operations
func TestConcurrentGetAndModify(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Create a VM first
	cfg := GetVMConfig("modify-test")
	v := vm.New(cfg, h.Config)
	if err := v.Create(); err != nil {
		t.Fatalf("Failed to create VM: %v", err)
	}

	var wg sync.WaitGroup
	errChan := make(chan error, 10)

	// Concurrent gets
	t.Run("ConcurrentGet", func(t *testing.T) {
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()

				_, err := vm.Get(h.Config, "modify-test")
				if err != nil {
					errChan <- err
				}
			}()
		}

		wg.Wait()
		close(errChan)

		// Check for errors
		for err := range errChan {
			if err != nil {
				t.Errorf("Concurrent get error: %v", err)
			}
		}
	})

	// Concurrent list
	t.Run("ConcurrentList", func(t *testing.T) {
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()

				_, err := vm.List(h.Config)
				if err != nil {
					errChan <- err
				}
			}()
		}

		wg.Wait()
		close(errChan)

		// Check for errors
		for err := range errChan {
			if err != nil {
				t.Errorf("Concurrent list error: %v", err)
			}
		}
	})
}

// TestRaceConditionCreate tests for race conditions during VM creation
func TestRaceConditionCreate(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	// Try to create the same VM name concurrently
	numGoroutines := 20
	var wg sync.WaitGroup
	errChan := make(chan error, numGoroutines)
	successCount := 0
	var countMu sync.Mutex

	cfg := &types.VMConfig{
		Name:   "race-test-vm",
		Base:   "nixos",
		VCPUs:  4,
		Memory: 4096,
	}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			v := vm.New(cfg, h.Config)
			if err := v.Create(); err != nil {
				errChan <- err
				return
			}

			countMu.Lock()
			successCount++
			countMu.Unlock()
		}()
	}

	wg.Wait()
	close(errChan)

	// At least one should succeed
	if successCount == 0 {
		t.Error("Expected at least one successful create")
	}

	// Others might have failed (directory already exists)
	// This is expected behavior
	t.Logf("Successful creates: %d, failures are expected for race condition", successCount)
}

// TestConcurrentListEmptyDirectory tests listing from empty directory concurrently
func TestConcurrentListEmptyDirectory(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	var wg sync.WaitGroup

	t.Run("ConcurrentListEmpty", func(t *testing.T) {
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()

				vms, err := vm.List(h.Config)
				if err != nil {
					t.Errorf("List error: %v", err)
				}

				if vms == nil {
					t.Error("Expected non-nil VM list")
				}
			}()
		}

		wg.Wait()
	})
}

// TestConcurrentDifferentVMOperations tests operations on different VMs concurrently
func TestConcurrentDifferentVMOperations(t *testing.T) {
	h := NewTestHelper(t)
	defer h.Cleanup(t)

	numVMs := 5
	var wg sync.WaitGroup

	// Create different VMs
	for i := 0; i < numVMs; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			cfg := &types.VMConfig{
				Name:   "diff-vm-" + string(rune('0'+idx)),
				Base:   "nixos",
				VCPUs:  4,
				Memory: 4096,
			}

			v := vm.New(cfg, h.Config)
			if err := v.Create(); err != nil {
				t.Errorf("Create error for vm-%d: %v", idx, err)
			}
		}(i)
	}

	wg.Wait()

	// Now do operations on different VMs concurrently
	t.Run("ConcurrentDifferentVMs", func(t *testing.T) {
		for i := 0; i < numVMs; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()

				name := "diff-vm-" + string(rune('0'+idx))

				// Get
				v, err := vm.Get(h.Config, name)
				if err != nil {
					t.Errorf("Get error for %s: %v", name, err)
					return
				}

				// Verify
				if v.Config.Name != name {
					t.Errorf("Expected name %s, got %s", name, v.Config.Name)
				}
			}(i)
		}

		wg.Wait()
	})

	// List all
	t.Run("ListAll", func(t *testing.T) {
		vms, err := vm.List(h.Config)
		if err != nil {
			t.Fatalf("List error: %v", err)
		}

		if len(vms) != numVMs {
			t.Errorf("Expected %d VMs, got %d", numVMs, len(vms))
		}
	})
}
