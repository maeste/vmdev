# Contributing to vmdev

Thank you for your interest in contributing to vmdev. This document provides guidelines for setting up your development environment, running tests, and submitting pull requests.

## Table of Contents

- [Development Setup](#development-setup)
- [Building the Project](#building-the-project)
- [Running Tests](#running-tests)
- [Code Style](#code-style)
- [Submitting Pull Requests](#submitting-pull-requests)
- [Issue Reporting](#issue-reporting)

## Development Setup

### Prerequisites

- **Go 1.25+**: Install from [golang.org](https://golang.org/doc/install) or use a version manager like [gvm](https://github.com/moovweb/gvm)
- **Nix**: Required for VM operations (install from [nixos.org](https://nixos.org/download.html))
- **golangci-lint**: Recommended for linting (optional but encouraged)

### Clone the Repository

```bash
git clone https://github.com/user/vmdev.git
cd vmdev
```

### Install Dependencies

```bash
go mod download
```

Or use the Makefile:

```bash
make deps
```

## Building the Project

### Build the Binary

```bash
make build
```

This creates the `vmdev` binary in the current directory.

### Other Build Targets

| Target | Description |
|--------|-------------|
| `make build` | Build the binary |
| `make test` | Run all tests |
| `make run` | Build and run |
| `make clean` | Remove build artifacts |
| `make lint` | Run golangci-lint |
| `make fmt` | Format code with go fmt |
| `make tidy` | Tidy go modules |
| `make install` | Install to $GOPATH/bin |

## Running Tests

### Run All Tests

```bash
make test
```

### Run Tests for Specific Packages

```bash
# Test config package
go test -v ./internal/config/...

# Test template package
go test -v ./internal/template/...

# Test VM operations
go test -v ./internal/vm/...
```

### Run Specific Test Functions

```bash
go test -v ./internal/config/... -run TestFunctionName
```

### Test Coverage

Generate coverage report:

```bash
go test -cover ./...
```

## Code Style

### Formatting

The project uses Go's standard formatting. Run before committing:

```bash
make fmt
```

### Linting

We use golangci-lint for linting:

```bash
make lint
```

### Naming Conventions

- **Packages**: Short, lowercase, descriptive (e.g., `vm`, `config`, `template`)
- **Types**: PascalCase (e.g., `VMConfig`, `GlobalConfig`)
- **Functions/Variables**: Snake_case (e.g., `vmConfig`, `loadConfig`)
- **Constants**: Snake_case with uppercase (e.g., `StatusRunning`)
- **Interfaces**: Add `er` suffix for single-method interfaces (e.g., `Reader`, `Writer`)

### Import Organization

Imports should be organized in three groups with blank lines between:

1. Standard library
2. Third-party packages
3. Internal packages

```go
import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/pkg/types"
)
```

### Error Handling

- Use custom error types from `internal/errors` for user-facing errors
- Provide helpful error messages with suggestions
- Wrap errors with context using `fmt.Errorf` and `%w`

```go
// Good: Custom error with suggestion
return errors.VMNotFound(name)

// Good: Wrapped error with context
return nil, fmt.Errorf("reading config: %w", err)
```

### Documentation

- Add doc comments to all exported functions and types
- Keep comments concise but descriptive
- Use proper grammar (capitalize first word, no period at end for brief comments)

```go
// VMConfig represents the configuration for a single virtual machine.
type VMConfig struct {
	// Name is the unique identifier for the VM.
	Name string `yaml:"name"`
	// ...
}
```

## Submitting Pull Requests

### Workflow

1. **Fork the Repository**: Click the "Fork" button on GitHub

2. **Create a Feature Branch**:

   ```bash
   git checkout -b feature/your-feature-name
   # or
   git checkout -b fix/issue-description
   ```

3. **Make Your Changes**: Implement your feature or fix

4. **Run Tests and Linting**:

   ```bash
   make test
   make fmt
   make lint
   ```

5. **Commit Your Changes**:

   ```bash
   git add .
   git commit -m "Add feature: description of changes"
   ```

   Follow [conventional commits](https://www.conventionalcommits.org/) format:
   - `feat: add new feature`
   - `fix: resolve bug`
   - `docs: update documentation`
   - `refactor: restructure code`
   - `test: add tests`

6. **Push to Your Fork**:

   ```bash
   git push origin feature/your-feature-name
   ```

7. **Create Pull Request**: Open a PR on GitHub

### PR Requirements

- All tests must pass
- Code must be formatted (`make fmt`)
- Linting must pass with no errors
- New features should include tests
- Update documentation if needed

### PR Description Template

```markdown
## Description
Brief description of the changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Documentation update
- [ ] Refactoring

## Testing
Describe testing performed

## Checklist
- [ ] Tests pass
- [ ] Code is formatted
- [ ] Linting passes
- [ ] Documentation updated (if applicable)
```

## Issue Reporting

### Bug Reports

Include:
- Clear description of the bug
- Steps to reproduce
- Expected vs actual behavior
- Environment details (OS, Go version, Nix version)

### Feature Requests

Include:
- Clear description of the feature
- Use case / motivation
- Proposed implementation approach (optional)

## Getting Help

- Open an issue for bugs or feature requests
- Check existing issues before creating new ones
- Be respectful and follow the [Code of Conduct](CODE_OF_CONDUCT.md)

## License

By contributing to vmdev, you agree that your contributions will be licensed under the project's [LICENSE](LICENSE) file.
