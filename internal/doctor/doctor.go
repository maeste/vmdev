package doctor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/pkg/types"
)

const (
	// MinimumNixVersion is the minimum required Nix version (2.10)
	MinimumNixVersion = 210

	// MinimumDiskSpaceGB is the minimum recommended disk space in GB
	MinimumDiskSpaceGB = 10

	// CheckNix is the check name for Nix installation
	CheckNix = "Nix installed (>=2.10)"
	// CheckKVM is the check name for KVM availability
	CheckKVM = "KVM available"
	// CheckTools is the check name for required tools
	CheckTools = "Required tools (git, ssh, zellij)"
	// CheckTemplates is the check name for templates directory
	CheckTemplates = "Templates directory"
	// CheckConfig is the check name for config validation
	CheckConfig = "Config file valid"
	// CheckDiskSpace is the check name for disk space
	CheckDiskSpace = "Sufficient disk space (>10GB)"
)

// Result represents the result of a diagnostic check
type Result struct {
	Name       string
	Passed     bool
	Message    string
	Suggestion string
}

// Checker performs system diagnostic checks
type Checker struct {
	config *types.GlobalConfig
}

// NewChecker creates a new doctor checker
func NewChecker() *Checker {
	return &Checker{}
}

// RunAll runs all diagnostic checks
func (c *Checker) RunAll() []Result {
	results := []Result{}

	// Run checks
	results = append(results, c.CheckNixInstalled())
	results = append(results, c.CheckKVM())
	results = append(results, c.CheckTools())
	results = append(results, c.CheckTemplates())
	results = append(results, c.CheckConfig())
	results = append(results, c.CheckDiskSpace())

	return results
}

// CheckNixInstalled verifies Nix is installed and version >= 2.10
func (c *Checker) CheckNixInstalled() Result {
	cmd := exec.Command("nix", "--version")
	output, err := cmd.Output()
	if err != nil {
		return Result{
			Name:       CheckNix,
			Passed:     false,
			Message:    "Nix is not installed",
			Suggestion: "Install Nix: sh <(curl -L https://nixos.org/nix/install)",
		}
	}

	// Parse version from output like "nix (Nix) 2.18.0" or "nix (Nix) 2.10.1"
	versionStr := string(output)
	versionMatch := regexp.MustCompile(`(\d+)\.(\d+)`).FindStringSubmatch(versionStr)
	if len(versionMatch) < 3 {
		return Result{
			Name:       CheckNix,
			Passed:     false,
			Message:    "Could not parse Nix version",
			Suggestion: "Ensure Nix is properly installed",
		}
	}

	major, _ := strconv.Atoi(versionMatch[1])
	minor, _ := strconv.Atoi(versionMatch[2])
	versionNum := major*100 + minor

	if versionNum < MinimumNixVersion {
		return Result{
			Name:       CheckNix,
			Passed:     false,
			Message:    fmt.Sprintf("Nix version %d.%d is too old (minimum 2.10 required)", major, minor),
			Suggestion: "Upgrade Nix: nix upgrade-nix",
		}
	}

	return Result{
		Name:       CheckNix,
		Passed:     true,
		Message:    fmt.Sprintf("Nix %d.%d installed", major, minor),
		Suggestion: "",
	}
}

// CheckKVM verifies KVM is available
func (c *Checker) CheckKVM() Result {
	kvmPath := "/dev/kvm"

	info, err := os.Stat(kvmPath)
	if os.IsNotExist(err) {
		return Result{
			Name:       CheckKVM,
			Passed:     false,
			Message:    "KVM device not found at /dev/kvm",
			Suggestion: "Enable KVM in BIOS/UEFI or ensure virtualization is enabled in your VM hypervisor",
		}
	}

	// Check if it's readable
	file, err := os.Open(kvmPath)
	if err != nil {
		return Result{
			Name:       CheckKVM,
			Passed:     false,
			Message:    "KVM device exists but is not readable",
			Suggestion: "Check permissions: ls -l /dev/kvm",
		}
	}
	file.Close()

	// Check if it's a character device
	mode := info.Mode()
	if !mode.IsRegular() && (mode&syscall.S_IFCHR) == 0 {
		return Result{
			Name:       CheckKVM,
			Passed:     false,
			Message:    "/dev/kvm is not a character device",
			Suggestion: "KVM may not be properly configured",
		}
	}

	return Result{
		Name:       CheckKVM,
		Passed:     true,
		Message:    "KVM is available",
		Suggestion: "",
	}
}

// CheckTools verifies required tools are in PATH
func (c *Checker) CheckTools() Result {
	requiredTools := []string{"git", "ssh", "zellij"}
	missing := []string{}

	for _, tool := range requiredTools {
		if _, err := exec.LookPath(tool); err != nil {
			missing = append(missing, tool)
		}
	}

	if len(missing) > 0 {
		return Result{
			Name:       CheckTools,
			Passed:     false,
			Message:    fmt.Sprintf("Missing tools: %s", strings.Join(missing, ", ")),
			Suggestion: "Install missing tools: nix profile install " + strings.Join(missing, " "),
		}
	}

	return Result{
		Name:       CheckTools,
		Passed:     true,
		Message:    "All required tools available (git, ssh, zellij)",
		Suggestion: "",
	}
}

// CheckTemplates verifies templates directory exists
func (c *Checker) CheckTemplates() Result {
	// Load config to get templates path
	cfg, err := config.Load()
	if err != nil {
		return Result{
			Name:       CheckTemplates,
			Passed:     false,
			Message:    "Failed to load config",
			Suggestion: "Check ~/.vmdev/config.yaml",
		}
	}

	templatesPath := cfg.Paths.Templates
	if _, err := os.Stat(templatesPath); os.IsNotExist(err) {
		return Result{
			Name:       CheckTemplates,
			Passed:     false,
			Message:    "Templates directory not found",
			Suggestion: fmt.Sprintf("Create templates directory: mkdir -p %s", templatesPath),
		}
	}

	// Check if templates directory has content
	entries, err := os.ReadDir(templatesPath)
	if err != nil || len(entries) == 0 {
		return Result{
			Name:       CheckTemplates,
			Passed:     false,
			Message:    "Templates directory is empty",
			Suggestion: "Add template categories: base, runtimes, ai-providers, zellij-layouts",
		}
	}

	return Result{
		Name:       CheckTemplates,
		Passed:     true,
		Message:    "Templates directory exists",
		Suggestion: "",
	}
}

// CheckConfig verifies config file is valid YAML
func (c *Checker) CheckConfig() Result {
	cfg, err := config.Load()
	if err != nil {
		return Result{
			Name:       CheckConfig,
			Passed:     false,
			Message:    fmt.Sprintf("Config load failed: %v", err),
			Suggestion: "Check ~/.vmdev/config.yaml syntax",
		}
	}

	// Validate the config
	if err := config.Validate(cfg); err != nil {
		return Result{
			Name:       CheckConfig,
			Passed:     false,
			Message:    fmt.Sprintf("Config validation failed: %v", err),
			Suggestion: "Fix the configuration errors",
		}
	}

	return Result{
		Name:       CheckConfig,
		Passed:     true,
		Message:    "Config file is valid",
		Suggestion: "",
	}
}

// CheckDiskSpace verifies sufficient disk space is available
func (c *Checker) CheckDiskSpace() Result {
	// Get the home directory to check disk space
	home, err := os.UserHomeDir()
	if err != nil {
		return Result{
			Name:       CheckDiskSpace,
			Passed:     false,
			Message:    "Could not determine home directory",
			Suggestion: "Check system configuration",
		}
	}

	// Get disk usage for the home partition
	var stat syscall.Statfs_t
	if err := syscall.Statfs(home, &stat); err != nil {
		return Result{
			Name:       CheckDiskSpace,
			Passed:     false,
			Message:    "Could not get disk usage",
			Suggestion: "Check filesystem access",
		}
	}

	// Calculate available space in GB
	availableBytes := stat.Bavail * uint64(stat.Bsize)
	availableGB := availableBytes / (1024 * 1024 * 1024)

	if availableGB < MinimumDiskSpaceGB {
		return Result{
			Name:       CheckDiskSpace,
			Passed:     false,
			Message:    fmt.Sprintf("Only %dGB available (recommended: >%dGB)", availableGB, MinimumDiskSpaceGB),
			Suggestion: "Free up disk space or use a different partition",
		}
	}

	return Result{
		Name:       CheckDiskSpace,
		Passed:     true,
		Message:    fmt.Sprintf("%dGB available", availableGB),
		Suggestion: "",
	}
}

// CountFailed returns the number of failed checks
func CountFailed(results []Result) int {
	count := 0
	for _, r := range results {
		if !r.Passed {
			count++
		}
	}
	return count
}

// CountPassed returns the number of passed checks
func CountPassed(results []Result) int {
	count := 0
	for _, r := range results {
		if r.Passed {
			count++
		}
	}
	return count
}

// AllPassed returns true if all checks passed
func AllPassed(results []Result) bool {
	return CountFailed(results) == 0
}

// GetConfigPath returns the config path from the loaded config
func GetConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".vmdev", "config.yaml"), nil
}
