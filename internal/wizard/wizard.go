package wizard

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/AlecAivazis/survey/v2"
	"github.com/AlecAivazis/survey/v2/terminal"
	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/internal/output"
	"github.com/user/vmdev/internal/template"
	"github.com/user/vmdev/pkg/types"
)

// AvailableRuntimes is the default list of available runtimes
var AvailableRuntimes = []string{
	"python311",
	"python312",
	"nodejs18",
	"nodejs20",
	"nodejs22",
	"go1.21",
	"go1.22",
	"rust-stable",
	"java17",
	"java21",
}

// AvailableAIProviders is the default list of available AI providers
var AvailableAIProviders = []string{
	"claude-sonnet",
	"claude-haiku",
	"gpt-4",
	"gpt-4-turbo",
	"gpt-35-turbo",
	"gemini-pro",
	"none",
}

// DefaultVCPUs is the default number of virtual CPUs
const DefaultVCPUs = 4

// DefaultMemoryMB is the default amount of RAM in MB
const DefaultMemoryMB = 4096

// MinVCPUs is the minimum allowed vCPUs
const MinVCPUs = 1

// MaxVCPUs is the maximum allowed vCPUs
const MaxVCPUs = 16

// MinMemoryMB is the minimum allowed memory in MB
const MinMemoryMB = 1024

// MaxMemoryMB is the maximum allowed memory in MB
const MaxMemoryMB = 32768

// defaultSSHKeyPaths is the list of default SSH key paths to check
var defaultSSHKeyPaths = []string{
	"~/.ssh/id_ed25519.pub",
	"~/.ssh/id_rsa.pub",
	"~/.ssh/id_ecdsa.pub",
}

// findDefaultSSHKey finds the first available default SSH public key
func findDefaultSSHKey() (string, string) {
	for _, path := range defaultSSHKeyPaths {
		expandedPath := os.ExpandEnv(path)
		if _, err := os.Stat(expandedPath); err == nil {
			// Return the file path and the key name (e.g., "id_ed25519")
			// Extract just the key name from the path
			keyName := strings.TrimSuffix(filepath.Base(expandedPath), ".pub")
			return expandedPath, keyName
		}
	}

	return "", ""
}

// Config holds the wizard configuration state
type Config struct {
	Name               string
	Base              string
	Runtimes          []string
	AIProvider        string
	VCPUs             int
	Memory            int
	Skills            []string
	SSHAuthorizedKeys []string
}

// RunInteractiveWizard runs the interactive wizard to create a VM configuration
func RunInteractiveWizard() (*Config, error) {
	// Set up Ctrl+C handler
	interruptChan := make(chan os.Signal, 1)
	signal.Notify(interruptChan, os.Interrupt, syscall.SIGTERM)

	doneChan := make(chan struct{})

	var result *Config
	var runErr error

	go func() {
		result, runErr = runWizard()
		close(doneChan)
	}()

	select {
	case <-interruptChan:
		// Handle Ctrl+C gracefully
		signal.Stop(interruptChan)
		fmt.Println()
		output.Warningln("Wizard cancelled. No changes made.")
		return nil, fmt.Errorf("wizard cancelled")
	case <-doneChan:
		if runErr != nil {
			// Check if it's a user cancellation
			if runErr == terminal.InterruptErr {
				fmt.Println()
				output.Warningln("Wizard cancelled. No changes made.")
				return nil, fmt.Errorf("wizard cancelled")
			}
			return nil, runErr
		}
		return result, nil
	}
}

func runWizard() (*Config, error) {
	// Load config to get defaults
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	// Discover available templates
	templateManager := template.NewManager(cfg.Paths.Templates)
	runtimes, err := discoverRuntimes(templateManager)
	if err != nil {
		// Use defaults if template discovery fails
		runtimes = AvailableRuntimes
	}

	aiProviders, err := discoverAIProviders(templateManager)
	if err != nil {
		// Use defaults if template discovery fails
		aiProviders = AvailableAIProviders
	}

	// Apply defaults
	vcpus := DefaultVCPUs
	if cfg.Defaults.VCPUs > 0 {
		vcpus = cfg.Defaults.VCPUs
	}

	memory := DefaultMemoryMB
	if cfg.Defaults.Memory > 0 {
		memory = cfg.Defaults.Memory
	}

	baseTemplate := cfg.Defaults.BaseTemplate
	if baseTemplate == "" {
		baseTemplate = "minimal"
	}

	// Step 1: Get VM name
	name, err := promptVMName()
	if err != nil {
		return nil, err
	}

	// Step 2: Select runtimes (multi-select)
	runtimesSelected, err := promptRuntimes(runtimes)
	if err != nil {
		return nil, err
	}

	// Step 3: Select AI provider (single-select)
	aiProvider, err := promptAIProvider(aiProviders)
	if err != nil {
		return nil, err
	}

	// Step 4: Configure resources
	vcpus, memory, err = promptResources(vcpus, memory)
	if err != nil {
		return nil, err
	}

	// Step 5: Configure SSH key
	sshAuthorizedKeys, err := promptSSHKey()
	if err != nil {
		return nil, err
	}

	// Step 6: Show preview
	previewConfig := &Config{
		Name:               name,
		Base:              baseTemplate,
		Runtimes:          runtimesSelected,
		AIProvider:        aiProvider,
		VCPUs:             vcpus,
		Memory:            memory,
		SSHAuthorizedKeys: sshAuthorizedKeys,
	}

	showPreview(previewConfig)

	// Step 7: Confirm creation
	confirmed, err := promptConfirmation(name)
	if err != nil {
		return nil, err
	}

	if !confirmed {
		output.Warningln("VM creation cancelled.")
		return nil, fmt.Errorf("wizard cancelled")
	}

	return previewConfig, nil
}

func promptVMName() (string, error) {
	var name string

	prompt := &survey.Input{
		Message: "Enter VM name:",
		Help:    "Must start with a letter and contain only letters, numbers, and dashes (max 32 characters)",
	}

	// Use survey to ask for the name with validation
	err := survey.AskOne(prompt, &name, survey.WithValidator(func(val interface{}) error {
		str, ok := val.(string)
		if !ok {
			return fmt.Errorf("invalid input type")
		}
		return validateVMName(str)
	}))

	if err != nil {
		return "", err
	}

	return name, nil
}

func validateVMName(name string) error {
	// Check for valid characters: alphanumeric and dashes only
	// Must start with a letter
	matched, err := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9-]*$`, name)
	if err != nil {
		return fmt.Errorf("validating name: %w", err)
	}
	if !matched {
		return fmt.Errorf("must start with a letter and contain only letters, numbers, and dashes")
	}
	if len(name) > 32 {
		return fmt.Errorf("maximum 32 characters allowed")
	}
	if len(name) == 0 {
		return fmt.Errorf("name cannot be empty")
	}
	return nil
}

func promptRuntimes(availableRuntimes []string) ([]string, error) {
	// Build options with descriptions
	options := make([]string, len(availableRuntimes))
	copy(options, availableRuntimes)

	var selected []string
	prompt := &survey.MultiSelect{
		Message: "Select runtimes to install:",
		Help:    "Use spacebar to select/deselect, enter to confirm",
		Options: options,
		Default: []string{},
	}

	err := survey.AskOne(prompt, &selected)
	if err != nil {
		return nil, err
	}

	return selected, nil
}

func promptAIProvider(availableProviders []string) (string, error) {
	// Build options with descriptions
	options := make([]string, len(availableProviders))
	copy(options, availableProviders)

	// Put "none" at the end
	var sortedOptions []string
	for _, opt := range options {
		if opt != "none" {
			sortedOptions = append(sortedOptions, opt)
		}
	}
	sortedOptions = append(sortedOptions, "none")

	var selected string
	prompt := &survey.Select{
		Message: "Select AI provider:",
		Help:    "Choose an AI assistant to pre-configure (or 'none' to skip)",
		Options: sortedOptions,
		Default: "none",
	}

	err := survey.AskOne(prompt, &selected)
	if err != nil {
		return "", err
	}

	if selected == "none" {
		return "", nil
	}

	return selected, nil
}

func promptResources(defaultVCPUs, defaultMemory int) (int, int, error) {
	vcpuStr := fmt.Sprintf("%d", defaultVCPUs)
	memoryStr := fmt.Sprintf("%d", defaultMemory)

	// Prompt for vCPUs
	vPrompt := &survey.Input{
		Message: "Number of virtual CPUs:",
		Help:    fmt.Sprintf("Enter a number between %d and %d", MinVCPUs, MaxVCPUs),
		Default: vcpuStr,
	}

	err := survey.AskOne(vPrompt, &vcpuStr, survey.WithValidator(func(val interface{}) error {
		str, ok := val.(string)
		if !ok {
			return fmt.Errorf("invalid input type")
		}
		var v int
		if _, err := fmt.Sscanf(str, "%d", &v); err != nil {
			return fmt.Errorf("please enter a valid number")
		}
		if v < MinVCPUs || v > MaxVCPUs {
			return fmt.Errorf("must be between %d and %d", MinVCPUs, MaxVCPUs)
		}
		return nil
	}))
	if err != nil {
		return 0, 0, err
	}

	vcpus := defaultVCPUs
	fmt.Sscanf(vcpuStr, "%d", &vcpus)

	// Prompt for memory
	mPrompt := &survey.Input{
		Message: "Amount of RAM (MB):",
		Help:    fmt.Sprintf("Enter a number between %d and %d MB", MinMemoryMB, MaxMemoryMB),
		Default: memoryStr,
	}

	err = survey.AskOne(mPrompt, &memoryStr, survey.WithValidator(func(val interface{}) error {
		str, ok := val.(string)
		if !ok {
			return fmt.Errorf("invalid input type")
		}
		var m int
		if _, err := fmt.Sscanf(str, "%d", &m); err != nil {
			return fmt.Errorf("please enter a valid number")
		}
		if m < MinMemoryMB || m > MaxMemoryMB {
			return fmt.Errorf("must be between %d and %d MB", MinMemoryMB, MaxMemoryMB)
		}
		return nil
	}))
	if err != nil {
		return 0, 0, err
	}

	memory := defaultMemory
	fmt.Sscanf(memoryStr, "%d", &memory)

	return vcpus, memory, nil
}

func promptSSHKey() ([]string, error) {
	// Find default SSH key
	defaultKeyPath, defaultKeyName := findDefaultSSHKey()

	// Build help message
	var helpMsg string
	if defaultKeyPath != "" {
		helpMsg = fmt.Sprintf("Press Enter to use %s, or enter custom path", defaultKeyName)
	} else {
		helpMsg = "Enter path to SSH public key (or press Enter to skip)"
	}

	// Prompt for SSH key path
	var keyPath string
	prompt := &survey.Input{
		Message: "SSH public key file:",
		Help:    helpMsg,
		Default: defaultKeyPath,
	}

	err := survey.AskOne(prompt, &keyPath)
	if err != nil {
		return nil, err
	}

	// If user entered nothing, use default if available
	if keyPath == "" && defaultKeyPath != "" {
		keyPath = defaultKeyPath
	}

	// If still empty, return no keys
	if keyPath == "" {
		return []string{}, nil
	}

	// Read the SSH key file
	keyContent, err := os.ReadFile(os.ExpandEnv(keyPath))
	if err != nil {
		return nil, fmt.Errorf("failed to read SSH key file: %w", err)
	}

	// Return the trimmed key
	return []string{strings.TrimSpace(string(keyContent))}, nil
}

func showPreview(cfg *Config) {
	output.BoldHighlightln("\n=== VM Configuration Preview ===")
	fmt.Printf("  Name:       %s\n", output.Highlight(cfg.Name))
	fmt.Printf("  Base:       %s\n", cfg.Base)
	fmt.Printf("  Runtimes:   %s\n", strings.Join(cfg.Runtimes, ", "))
	if cfg.AIProvider != "" {
		fmt.Printf("  AI Provider: %s\n", cfg.AIProvider)
	} else {
		fmt.Printf("  AI Provider: none\n")
	}
	fmt.Printf("  vCPUs:      %d\n", cfg.VCPUs)
	fmt.Printf("  Memory:     %d MB\n", cfg.Memory)
	if len(cfg.SSHAuthorizedKeys) > 0 {
		fmt.Printf("  SSH Key:    configured\n")
	} else {
		fmt.Printf("  SSH Key:    none (SSH access will not work!)\n")
	}
	fmt.Println()
}

func promptConfirmation(vmName string) (bool, error) {
	var confirmed bool
	prompt := &survey.Confirm{
		Message: fmt.Sprintf("Create VM %q with the above configuration?", vmName),
		Default: true,
	}

	err := survey.AskOne(prompt, &confirmed)
	if err != nil {
		return false, err
	}

	return confirmed, nil
}

// discoverRuntimes discovers available runtime templates
func discoverRuntimes(mgr *template.Manager) ([]string, error) {
	templates, err := mgr.DiscoverByCategory(template.CategoryRuntime)
	if err != nil {
		return nil, err
	}

	if len(templates) == 0 {
		return AvailableRuntimes, nil
	}

	var runtimes []string
	for _, t := range templates {
		runtimes = append(runtimes, t.Name)
	}

	return runtimes, nil
}

// discoverAIProviders discovers available AI provider templates
func discoverAIProviders(mgr *template.Manager) ([]string, error) {
	templates, err := mgr.DiscoverByCategory(template.CategoryAIProvider)
	if err != nil {
		return nil, err
	}

	if len(templates) == 0 {
		return AvailableAIProviders, nil
	}

	var providers []string
	for _, t := range templates {
		providers = append(providers, t.Name)
	}

	return providers, nil
}

// ToVMConfig converts wizard Config to types.VMConfig
func (w *Config) ToVMConfig() *types.VMConfig {
	return &types.VMConfig{
		Name:               w.Name,
		Base:              w.Base,
		Runtimes:          w.Runtimes,
		AIProvider:        w.AIProvider,
		VCPUs:             w.VCPUs,
		Memory:            w.Memory,
		SSHPort:           0,
		Skills:            w.Skills,
		SSHAuthorizedKeys: w.SSHAuthorizedKeys,
	}
}
