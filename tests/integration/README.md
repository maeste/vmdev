# Integration Tests

This directory contains integration tests for the vmdev project that test the full VM lifecycle with mocked nix commands.

## Test Structure

- `helpers_test.go` - Helper functions and utilities for integration tests
- `vm_lifecycle_test.go` - Tests for VM lifecycle (create, start, stop, delete)
- `template_test.go` - Tests for template composition
- `concurrency_test.go` - Tests for concurrent operations
- `error_test.go` - Tests for error handling scenarios

## Running Tests

### Run all tests
```bash
go test -v ./tests/integration/...
```

### Run specific test file
```bash
go test -v ./tests/integration/vm_lifecycle_test.go
```

### Run specific test
```bash
go test -v -run TestVMLifecycle ./tests/integration/...
```

### Run with short flag (skip long-running tests)
```bash
go test -v -short ./tests/integration/...
```

## Mocking

The integration tests use mocked nix commands to avoid requiring actual Nix installation. The mocks simulate:

- `nix --version` - Returns mock version string
- `nix run` - Simulates VM startup (exits immediately in tests)
- `nix build` - Simulates VM build (exits successfully)
- `pgrep` - Returns exit code 1 (VM not running)
- `pkill` - Returns exit code 0 (stop command succeeds)

## Test Coverage

### VM Lifecycle Tests
- Create VM with various configurations
- Get existing VM
- Start/Stop cycle
- Delete VM
- Config persistence

### Template Tests
- Template discovery
- Template loading
- Template composition
- Template path generation
- Error handling for missing templates

### Error Handling Tests
- VM not found errors
- Invalid VM names
- Template not found errors
- Config validation errors
- Error code constants

### Concurrency Tests
- Concurrent VM creation
- Concurrent VM listing
- Concurrent operations on same/different VMs
- Race condition handling

## CI Integration

The tests are integrated into the GitHub Actions CI workflow (`.github/workflows/ci.yml`):

1. **Unit Tests** - Run with `-short` flag
2. **Integration Tests** - Run with mocked nix binaries
3. **Build** - Verify compilation
4. **Lint** - Run golangci-lint

## Test Helpers

The `helpers_test.go` file provides:

- `NewTestHelper()` - Creates test environment with temp directories
- `SetupMockNixBinaries()` - Creates mock nix commands
- `SetupMockNixBinariesWithRunningVM()` - Mocks where VM appears running
- `SetupTemplateDir()` - Creates template directory structure
- `VerifyFileExists()` / `VerifyFileNotExists()` - File existence checks
- `VerifyFileContains()` - Content verification

## Notes

- Integration tests create temporary directories that are cleaned up after each test
- Tests are designed to run in parallel (use `t.Parallel()` where applicable)
- Mock binaries are added to PATH during test execution
- The mock simulates basic VM operations without actually starting a VM
