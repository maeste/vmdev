.PHONY: build test run clean lint help manpages bench

# Binary name
BINARY := vmdev

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

# Build flags for optimized binary
# -s: Omit symbol table and debug info
# -w: Omit DWARF symbol table
# -X: Set version variable
# -trimpath: Remove file system paths from binaries
# -buildmode=pie: Position Independent Executable for smaller size
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-s -w -X github.com/user/vmdev/cmd.Version=$(VERSION) -X github.com/user/vmdev/cmd.BuildTime=$(BUILD_TIME)"

# Build flags for optimizations
# -tags "netgo" uses pure Go DNS resolver
# -tags "osusergo" uses pure Go user lookup
# -tags "embed" enables static embedding (if needed)
BUILD_TAGS := netgo,osusergo

# Additional build flags for size optimization
# -trimpath: Remove file system paths
# -buildmode=pie: Position Independent Executable
# -ldflags "-s -w": Strip symbols
GOFLAGS := -trimpath -buildmode=pie

# Man pages directory
MANDIR := docs/man

# Main targets

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the binary (optimized for size and performance)
	$(GOBUILD) $(GOFLAGS) -tags $(BUILD_TAGS) $(LDFLAGS) -o $(BINARY) .

test: ## Run tests
	$(GOTEST) -v ./...

bench: ## Run benchmarks
	$(GOTEST) -bench=. -benchmem -count=3 ./...

run: build ## Build and run
	./$(BINARY)

clean: ## Clean build artifacts
	$(GOCLEAN)
	rm -f $(BINARY)

lint: ## Run linter (requires golangci-lint)
	golangci-lint run ./...

fmt: ## Format code
	$(GOCMD) fmt ./...

tidy: ## Tidy go modules
	$(GOMOD) tidy

deps: ## Download dependencies
	$(GOGET) -d -v ./...

# Development targets

dev: build test ## Build and test

all: deps fmt lint build test ## Run all checks and build

# Install targets

install: build ## Install binary to GOPATH/bin
	cp $(BINARY) $(GOPATH)/bin/

uninstall: ## Remove binary from GOPATH/bin
	rm -f $(GOPATH)/bin/$(BINARY)

# Man page generation
manpages: build ## Generate man pages in docs/man/
	@mkdir -p $(MANDIR)
	@# Generate man page for root command
	./$(BINARY) man > $(MANDIR)/vmdev.1
	@# Generate man pages for subcommands
	./$(BINARY) create --help > $(MANDIR)/vmdev-create.1 2>/dev/null || true
	./$(BINARY) start --help > $(MANDIR)/vmdev-start.1 2>/dev/null || true
	./$(BINARY) stop --help > $(MANDIR)/vmdev-stop.1 2>/dev/null || true
	./$(BINARY) delete --help > $(MANDIR)/vmdev-delete.1 2>/dev/null || true
	./$(BINARY) list --help > $(MANDIR)/vmdev-list.1 2>/dev/null || true
	./$(BINARY) info --help > $(MANDIR)/vmdev-info.1 2>/dev/null || true
	./$(BINARY) ssh --help > $(MANDIR)/vmdev-ssh.1 2>/dev/null || true
	./$(BINARY) update --help > $(MANDIR)/vmdev-update.1 2>/dev/null || true
	./$(BINARY) rebuild --help > $(MANDIR)/vmdev-rebuild.1 2>/dev/null || true
	./$(BINARY) template --help > $(MANDIR)/vmdev-template.1 2>/dev/null || true
	./$(BINARY) template list --help > $(MANDIR)/vmdev-template-list.1 2>/dev/null || true
	./$(BINARY) template show --help > $(MANDIR)/vmdev-template-show.1 2>/dev/null || true
	./$(BINARY) doctor --help > $(MANDIR)/vmdev-doctor.1 2>/dev/null || true
	./$(BINARY) logs --help > $(MANDIR)/vmdev-logs.1 2>/dev/null || true
	./$(BINARY) completion --help > $(MANDIR)/vmdev-completion.1 2>/dev/null || true
	@echo "Man pages generated in $(MANDIR)/"

# Install man pages
install-manpages: manpages ## Install man pages to system location
	@# Linux
	@if [ -d /usr/share/man/man1 ]; then \
		cp $(MANDIR)/*.1 /usr/share/man/man1/ || true; \
		gzip /usr/share/man/man1/vmdev*.1 || true; \
	fi
	@# Check for mandb
	@which mandb >/dev/null 2>&1 && mandb 2>/dev/null || true
	@echo "Man pages installed (run 'man vmdev' to view)"
