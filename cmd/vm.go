package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/internal/errors"
	"github.com/user/vmdev/internal/output"
	"github.com/user/vmdev/internal/progress"
	"github.com/user/vmdev/internal/vm"
	"github.com/user/vmdev/internal/wizard"
	"github.com/user/vmdev/pkg/types"
	"gopkg.in/yaml.v3"
)

// ============ CREATE COMMAND ============

var createFlags struct {
	runtime        string
	ai             string
	vcpu           int
	memory         int
	interactive    bool
	skills         string
	claudeTemplate string
	claudeConfig   string
	claudeMount    string
	sshKey         string
}

var createCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new microVM",
	Long: `Create a new microVM with the specified name.

This command creates a new NixOS-based microVM with the following features:
  - Configurable CPU and memory resources
  - Optional programming runtimes (Python, Node.js, Go, Rust, etc.)
  - Optional AI provider integration (Claude, GPT, etc.)
  - Automatic SSH access configuration
  - Shared projects directory mounted from host
  - Claude Code configuration sharing (isolated by default)

CLAUDE CONFIG BEHAVIOR (IMPORTANT):
  By default, when using --claude-template or --claude-config, the Claude
  configuration is COPIED into the VM's storage directory. This provides:
  - Full isolation between VMs (changes in one don't affect others)
  - Ephemeral changes (lost on rebuild/restart by default)
  - Use 'vmdev persist-claude <name>' to save changes back to host

  Use --claude-mount for direct mount (shared, no isolation):
  - Changes are immediately reflected on host
  - Useful for development workflows requiring instant sync
  - Mutually exclusive with --claude-template and --claude-config

If no arguments are provided, runs in interactive mode with guided prompts.

Examples:
  # Create VM with default settings (interactive)
  vmdev create

  # Create VM with name and runtime
  vmdev create dev --runtime python311,nodejs20

  # Create VM with AI provider
  vmdev create ai --ai claude-sonnet

  # Create VM with custom resources
  vmdev create heavy --vcpu 8 --memory 16384

  # Create VM with Claude config template (copied for isolation)
  vmdev create dev --claude-template coding

  # Create VM with custom Claude config (copied for isolation)
  vmdev create dev --claude-config /path/to/claude/config

  # Create VM with directly mounted Claude config (shared, no isolation)
  vmdev create dev --claude-mount ~/.claude

  # Persist changes from VM back to host
  vmdev persist-claude dev

  # Create VM in interactive mode
  vmdev create -i`,
	Args: cobra.RangeArgs(0, 1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Determine if we should run in interactive mode
		interactive := createFlags.interactive

		// If no arguments provided, run in interactive mode
		if len(args) == 0 {
			interactive = true
		}

		if interactive {
			return runCreateInteractive()
		}

		// Non-interactive mode with arguments
		if len(args) == 0 {
			return errors.ValidationError("name", "VM name is required (or use --interactive for guided creation)")
		}
		name := args[0]
		return runCreate(name, createFlags.runtime, createFlags.ai, createFlags.vcpu, createFlags.memory, createFlags.skills, createFlags.claudeTemplate, createFlags.claudeConfig, createFlags.claudeMount, createFlags.sshKey)
	},
}

func init() {
	createCmd.Flags().StringVar(&createFlags.runtime, "runtime", "", "Comma-separated list of runtimes (e.g., python311,nodejs20)")
	createCmd.Flags().StringVar(&createFlags.ai, "ai", "", "AI provider (e.g., claude-sonnet, gpt-4)")
	createCmd.Flags().IntVar(&createFlags.vcpu, "vcpu", 4, "Number of virtual CPUs")
	createCmd.Flags().IntVar(&createFlags.memory, "memory", 4096, "Amount of RAM in MB")
	createCmd.Flags().BoolVarP(&createFlags.interactive, "interactive", "i", false, "Run in interactive mode with guided prompts")
	createCmd.Flags().StringVar(&createFlags.skills, "skills", "", "Comma-separated list of per-VM skills to mount (e.g., myskill1,myskill2)")
	createCmd.Flags().StringVar(&createFlags.claudeTemplate, "claude-template", "", "Claude config template to use (default, minimal, coding)")
	createCmd.Flags().StringVar(&createFlags.claudeConfig, "claude-config", "", "Path to custom Claude config directory (copied into VM for isolation)")
	createCmd.Flags().StringVar(&createFlags.claudeMount, "claude-mount", "", "Path to directly mount Claude config (shared, no isolation)")
	createCmd.Flags().StringVar(&createFlags.sshKey, "ssh-key", "", "Path to SSH public key file (default: ~/.ssh/id_ed25519.pub or ~/.ssh/id_rsa.pub)")
}

func runCreate(name, runtimeStr, aiProvider string, vcpu, memory int, skillsStr, claudeTemplate, claudeConfig string, claudeMount string, sshKey string) error {
	// Validate VM name
	if err := validateVMName(name); err != nil {
		return err
	}

	// Handle SSH key
	var sshAuthorizedKeys []string
	if sshKey != "" {
		key, err := os.ReadFile(os.ExpandEnv(sshKey))
		if err != nil {
			return fmt.Errorf("failed to read SSH key file: %w", err)
		}
		sshAuthorizedKeys = []string{strings.TrimSpace(string(key))}
	}

	// Validate claude config flags - mount is mutually exclusive with template/config
	if claudeMount != "" && (claudeTemplate != "" || claudeConfig != "") {
		return errors.ValidationError("", "cannot use --claude-mount with --claude-template or --claude-config flags")
	}

	// Load config
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	vmDir := filepath.Join(cfg.Paths.VMs, name)

	// Check if VM already exists
	if _, err := os.Stat(vmDir); err == nil {
		return errors.VMExists(name)
	}

	// Parse runtimes
	var runtimes []string
	if runtimeStr != "" {
		runtimes = strings.Split(runtimeStr, ",")
		for i := range runtimes {
			runtimes[i] = strings.TrimSpace(runtimes[i])
		}
	}

	// Parse skills
	var skills []string
	if skillsStr != "" {
		skills = strings.Split(skillsStr, ",")
		for i := range skills {
			skills[i] = strings.TrimSpace(skills[i])
		}
	}

	// Get default base template
	baseTemplate := cfg.Defaults.BaseTemplate
	if baseTemplate == "" {
		baseTemplate = "minimal"
	}

	// Handle Claude config - default is copy mode (isolated)
	var claudeShare *types.ClaudeShareConfig

	// Check if using mount mode (direct share, no isolation)
	if claudeMount != "" {
		claudeShare = &types.ClaudeShareConfig{
			Source: claudeMount,
			Mode:   "mount",
		}
	} else if claudeTemplate != "" || claudeConfig != "" {
		// Default to copy mode (isolated)
		sourcePath := claudeConfig
		if sourcePath == "" {
			// Default source path is ~/.claude
			sourcePath = os.ExpandEnv("$HOME/.claude")
		}

		// Validate that the source path exists
		if _, err := os.Stat(sourcePath); err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("Claude config source path does not exist: %s", sourcePath)
			}
			return fmt.Errorf("error checking Claude config source path: %w", err)
		}

		// Create the VM directory first so we can copy the config there
		if err := os.MkdirAll(vmDir, 0755); err != nil {
			return errors.OperationFailed("creating VM directory", err)
		}

		// Copy the Claude config to the VM directory (isolated copy)
		claudeVMPath := filepath.Join(vmDir, "claude")
		if err := copyDir(sourcePath, claudeVMPath); err != nil {
			// Clean up VM directory on failure
			os.RemoveAll(vmDir)
			return fmt.Errorf("failed to copy Claude config: %w", err)
		}

		claudeShare = &types.ClaudeShareConfig{
			Template:        claudeTemplate,
			Source:          claudeVMPath, // Use local copy path
			OriginalSource:  sourcePath,   // Store original for later persistence
			Mode:            "copy",       // Isolated copy mode
		}
	}

	// Create VM config
	vmCfg := &vm.Config{
		Name:               name,
		Base:               baseTemplate,
		Runtimes:           runtimes,
		AIProvider:         aiProvider,
		VCPUs:              vcpu,
		Memory:             memory,
		SSHPort:           2222, // Default SSH port on host
		Created:            time.Now(),
		Skills:             skills,
		Claude:             claudeShare,
		SSHAuthorizedKeys: sshAuthorizedKeys,
	}

	// Create VM instance
	v := vm.New(vmCfg, cfg)

	// Load secrets for this VM (optional - don't fail if secrets can't be loaded)
	if err := v.LoadSecrets(cfg); err != nil {
		// Log a warning but don't fail - secrets are optional
		output.Warningln("Warning: Could not load secrets (this is optional)")
	}

	// Create VM directory
	output.Infof("[1/4] Creating VM directory...\n")
	if err := os.MkdirAll(vmDir, 0755); err != nil {
		return errors.OperationFailed("creating VM directory", err)
	}

	// Generate flake.nix
	output.Infof("[2/4] Generating flake.nix...\n")
	if err := v.GenerateFlake(); err != nil {
		// Clean up on failure
		os.RemoveAll(vmDir)
		return errors.OperationFailed("generating flake.nix", err)
	}

	// Generate configuration.nix
	output.Infof("[3/4] Generating configuration.nix...\n")
	if err := v.GenerateConfig(); err != nil {
		os.RemoveAll(vmDir)
		return errors.OperationFailed("generating configuration.nix", err)
	}

	// Save VM config
	output.Infof("[4/4] Saving configuration...\n")
	if err := v.SaveConfig(); err != nil {
		os.RemoveAll(vmDir)
		return errors.OperationFailed("saving config", err)
	}

	// Build the VM (optional, can be done on start)
	output.Infof("Building VM (this may take a few minutes)...\n")
	if err := buildVM(vmDir); err != nil {
		return errors.OperationFailed("building VM", err)
	}

	output.Successf("VM %q created successfully!\n", name)
	output.Infof("  Run ")
	output.BoldHighlightf("vmdev start %s", name)
	output.Infof(" to start the VM\n")
	return nil
}

func runCreateInteractive() error {
	// Run the interactive wizard
	wizConfig, err := wizard.RunInteractiveWizard()
	if err != nil {
		// Check if it's a cancellation
		if err.Error() == "wizard cancelled" {
			return nil
		}
		return errors.OperationFailed("running wizard", err)
	}

	// Load config
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	vmDir := filepath.Join(cfg.Paths.VMs, wizConfig.Name)

	// Check if VM already exists
	if _, err := os.Stat(vmDir); err == nil {
		return errors.VMExists(wizConfig.Name)
	}

	// Convert wizard config to VM config
	vmCfg := wizConfig.ToVMConfig()
	vmCfg.SSHPort = 2222 // Default SSH port on host
	vmCfg.Created = time.Now()

	// Create VM instance
	v := vm.New(vmCfg, cfg)

	// Load secrets for this VM (optional - don't fail if secrets can't be loaded)
	if err := v.LoadSecrets(cfg); err != nil {
		// Log a warning but don't fail - secrets are optional
		output.Warningln("Warning: Could not load secrets (this is optional)")
	}

	// Create VM directory
	output.Infof("[1/4] Creating VM directory...\n")
	if err := os.MkdirAll(vmDir, 0755); err != nil {
		return errors.OperationFailed("creating VM directory", err)
	}

	// Generate flake.nix
	output.Infof("[2/4] Generating flake.nix...\n")
	if err := v.GenerateFlake(); err != nil {
		// Clean up on failure
		os.RemoveAll(vmDir)
		return errors.OperationFailed("generating flake.nix", err)
	}

	// Generate configuration.nix
	output.Infof("[3/4] Generating configuration.nix...\n")
	if err := v.GenerateConfig(); err != nil {
		os.RemoveAll(vmDir)
		return errors.OperationFailed("generating configuration.nix", err)
	}

	// Save VM config
	output.Infof("[4/4] Saving configuration...\n")
	if err := v.SaveConfig(); err != nil {
		os.RemoveAll(vmDir)
		return errors.OperationFailed("saving config", err)
	}

	// Build the VM (optional, can be done on start)
	output.Infof("Building VM (this may take a few minutes)...\n")
	if err := buildVM(vmDir); err != nil {
		return errors.OperationFailed("building VM", err)
	}

	output.Successf("VM %q created successfully!\n", wizConfig.Name)
	output.Infof("  Run ")
	output.BoldHighlightf("vmdev start %s", wizConfig.Name)
	output.Infof(" to start the VM\n")
	return nil
}

func validateVMName(name string) error {
	// Use the errors package for validation
	if err := errors.ValidateVMName(name); err != nil {
		return err
	}
	// Check for valid characters: alphanumeric and dashes only (additional check)
	matched, err := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9-]*$`, name)
	if err != nil {
		return errors.ValidationError("name", err.Error())
	}
	if !matched {
		return errors.ValidationError("name", "must start with letter and contain only letters, numbers, and dashes")
	}
	if len(name) > 32 {
		return errors.ValidationError("name", "maximum 32 characters")
	}
	return nil
}

func buildVM(vmDir string) error {
	// Check if Nix is installed first
	if err := errors.CheckNixInstalled(); err != nil {
		return err
	}

	// Initialize git repo in VM directory if not present
	// This is required for Nix flakes to work properly
	gitDir := filepath.Join(vmDir, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		initCmd := exec.Command("git", "init")
		initCmd.Dir = vmDir
		initCmd.Stdout = os.Stdout
		initCmd.Stderr = os.Stderr
		if err := initCmd.Run(); err != nil {
			return errors.OperationFailed("initializing git in VM directory", err)
		}

		// Add files and commit to make the path tracked
		addCmd := exec.Command("git", "add", "-A")
		addCmd.Dir = vmDir
		if err := addCmd.Run(); err != nil {
			return errors.OperationFailed("adding files to git", err)
		}

		commitCmd := exec.Command("git", "commit", "-m", "Initial commit for VM")
		commitCmd.Dir = vmDir
		commitCmd.Stdout = os.Stdout
		commitCmd.Stderr = os.Stderr
		if err := commitCmd.Run(); err != nil {
			return errors.OperationFailed("creating initial commit", err)
		}
	}

	// Run nix build in the VM directory
	cmd := exec.Command("nix", "build", ".#nixosConfigurations.vm.config.system.build.vm", "--show-trace")
	cmd.Dir = vmDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Show progress indicator during build
	spinner := progress.NewSpinner("Building VM (this may take a few minutes)...")
	spinner.Start()

	if err := cmd.Run(); err != nil {
		spinner.Stop()
		return errors.NixCommandFailed("nix build", err)
	}

	spinner.Stop()
	return nil
}

// ============ LIST COMMAND ============

var listFlags struct {
	running bool
	json    bool
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all microVMs",
	Long: `List all existing microVMs and their current status.

Shows VM name, status (running/stopped/error), runtimes, AI provider,
creation date, and resource allocation.

Examples:
  # List all VMs
  vmdev list

  # Show only running VMs
  vmdev list --running

  # Output as JSON for scripting
  vmdev list --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runList(listFlags.running, listFlags.json)
	},
}

func init() {
	listCmd.Flags().BoolVar(&listFlags.running, "running", false, "Show only running VMs")
	listCmd.Flags().BoolVar(&listFlags.json, "json", false, "Output as JSON")
}

func runList(runningOnly, jsonOutput bool) error {
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	// Get all VMs
	vms, err := vm.List(cfg)
	if err != nil {
		return errors.OperationFailed("listing VMs", err)
	}

	// Filter if needed
	if runningOnly {
		var filtered []*vm.Info
		for _, v := range vms {
			if v.Status == types.StatusRunning {
				filtered = append(filtered, v)
			}
		}
		vms = filtered
	}

	// Output
	if jsonOutput {
		return outputListJSON(vms)
	}
	return outputListTable(vms)
}

func outputListJSON(vms []*vm.Info) error {
	type listEntry struct {
		Name     string `json:"name"`
		Status   string `json:"status"`
		Runtimes string `json:"runtimes,omitempty"`
		AI       string `json:"ai,omitempty"`
		Created  string `json:"created"`
		SSHPort  int    `json:"ssh_port"`
		VCPUs    int    `json:"vcpus"`
		Memory   int    `json:"memory"`
	}

	entries := make([]listEntry, len(vms))
	for i, v := range vms {
		runtimes := ""
		if len(v.Config.Runtimes) > 0 {
			runtimes = strings.Join(v.Config.Runtimes, ",")
		}
		entries[i] = listEntry{
			Name:     v.Config.Name,
			Status:   string(v.Status),
			Runtimes: runtimes,
			AI:       v.Config.AIProvider,
			Created:  v.Config.Created.Format("2006-01-02"),
			SSHPort:  v.Config.SSHPort,
			VCPUs:    v.Config.VCPUs,
			Memory:   v.Config.Memory,
		}
	}

	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return errors.OperationFailed("marshaling JSON", err)
	}
	fmt.Println(string(data))
	return nil
}

func outputListTable(vms []*vm.Info) error {
	// Ensure color functions are initialized
	output.EnsureColorEnabled()

	if len(vms) == 0 {
		output.Infoln("No VMs found. Run 'vmdev create <name>' to create one.")
		return nil
	}

	// Print header
	fmt.Printf("%-20s %-10s %-20s %-15s %s\n",
		output.BoldHighlight("NAME"),
		output.BoldHighlight("STATUS"),
		output.BoldHighlight("RUNTIMES"),
		output.BoldHighlight("AI"),
		output.BoldHighlight("CREATED"),
	)

	// Print each VM
	for _, v := range vms {
		runtimes := "-"
		if len(v.Config.Runtimes) > 0 {
			runtimes = strings.Join(v.Config.Runtimes, ",")
		}
		ai := "-"
		if v.Config.AIProvider != "" {
			ai = v.Config.AIProvider
		}

		// Status with color
		statusStr := string(v.Status)
		switch v.Status {
		case types.StatusRunning:
			statusStr = output.Success(statusStr)
		case types.StatusError:
			statusStr = output.Error(statusStr)
		case types.StatusStopped:
			statusStr = output.Warning(statusStr)
		}

		fmt.Printf("%-20s %-10s %-20s %-15s %s\n",
			output.Highlight(v.Config.Name),
			statusStr,
			runtimes,
			ai,
			v.Config.Created.Format("2006-01-02"),
		)
	}
	return nil
}

// ============ INFO COMMAND ============

var infoFlags struct {
	export bool
}

var infoCmd = &cobra.Command{
	Use:   "info <name>",
	Short: "Show detailed information about a microVM",
	Long: `Display detailed information about a specific VM.

Shows comprehensive VM details including:
  - Basic info (name, status, creation date)
  - Resource allocation (CPU, memory)
  - Installed runtimes
  - AI provider configuration
  - SSH access information

Examples:
  # Show VM information
  vmdev info myvm

  # Export configuration as YAML
  vmdev info myvm --export`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runInfo(args[0], infoFlags.export)
	},
}

func init() {
	infoCmd.Flags().BoolVar(&infoFlags.export, "export", false, "Export config as YAML")
}

func runInfo(name string, export bool) error {
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.OperationFailed("getting VM info", err)
	}

	if export {
		data, err := yaml.Marshal(v.Config)
		if err != nil {
			return errors.OperationFailed("exporting config", err)
		}
		fmt.Println(string(data))
		return nil
	}

	// Display info
	output.BoldHighlightf("VM Information: %s\n", name)

	statusStr := string(v.Status)
	switch v.Status {
	case types.StatusRunning:
		statusStr = output.Success(statusStr)
	case types.StatusError:
		statusStr = output.Error(statusStr)
	case types.StatusStopped:
		statusStr = output.Warning(statusStr)
	}

	fmt.Printf("\n%s\n", output.BoldHighlight("Basic Info:"))
	fmt.Printf("  Name:      %s\n", output.Highlight(v.Config.Name))
	fmt.Printf("  Status:    %s\n", statusStr)
	fmt.Printf("  Created:   %s\n", v.Config.Created.Format("2006-01-02 15:04"))

	fmt.Printf("\n%s\n", output.BoldHighlight("Resources:"))
	fmt.Printf("  VCPUs:     %d\n", v.Config.VCPUs)
	fmt.Printf("  Memory:    %d MB\n", v.Config.Memory)

	if len(v.Config.Runtimes) > 0 {
		fmt.Printf("\n%s\n", output.BoldHighlight("Runtimes:"))
		for _, r := range v.Config.Runtimes {
			fmt.Printf("  - %s\n", r)
		}
	}

	if v.Config.AIProvider != "" {
		fmt.Printf("\n%s\n", output.BoldHighlight("AI Provider:"))
		fmt.Printf("  %s\n", v.Config.AIProvider)
	}

	if len(v.Config.Skills) > 0 {
		fmt.Printf("\n%s\n", output.BoldHighlight("Skills:"))
		for _, s := range v.Config.Skills {
			fmt.Printf("  - %s\n", s)
		}
	}

	if v.Config.SSHPort > 0 {
		fmt.Printf("\n%s\n", output.BoldHighlight("SSH Access:"))
		fmt.Printf("  Port:      %d\n", v.Config.SSHPort)
		output.Successf("  Command:   vmdev ssh %s\n", name)
	}

	// Show secrets info (without exposing values)
	// We check the secrets directory but don't load secrets to avoid side effects
	secretFiles, err := listVMStoredSecrets(cfg, name)
	if err == nil && len(secretFiles) > 0 {
		fmt.Printf("\n%s\n", output.BoldHighlight("Secrets:"))
		fmt.Printf("  %s\n", output.Success("Configured"))
		fmt.Printf("  Keys: ")
		for i, sf := range secretFiles {
			if i > 0 {
				fmt.Printf(", ")
			}
			fmt.Printf("%s", sf)
		}
		fmt.Printf("\n")
	} else {
		fmt.Printf("\n%s\n", output.BoldHighlight("Secrets:"))
		fmt.Printf("  %s\n", output.Warning("None configured"))
	}

	return nil
}

// listVMStoredSecrets returns the list of secret file names for a VM
func listVMStoredSecrets(cfg *types.GlobalConfig, vmName string) ([]string, error) {
	secretsDir := cfg.Paths.Secrets
	if secretsDir == "" {
		return []string{}, nil
	}

	var secretFiles []string

	// Check global secrets
	globalDir := secretsDir
	entries, err := os.ReadDir(globalDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if isKnownSecretFile(entry.Name()) {
				secretFiles = append(secretFiles, entry.Name())
			}
		}
	}

	// Check per-VM secrets
	vmDir := filepath.Join(secretsDir, vmName)
	entries, err = os.ReadDir(vmDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if isKnownSecretFile(entry.Name()) {
				secretFiles = append(secretFiles, entry.Name())
			}
		}
	}

	return secretFiles, nil
}

// isKnownSecretFile checks if a file name is a known secret
func isKnownSecretFile(name string) bool {
	return name == "anthropic.key" || name == "openai.key" || name == "github.token"
}

// ============ START COMMAND ============

var startCmd = &cobra.Command{
	Use:   "start <name>",
	Short: "Start a microVM",
	Long: `Start an existing microVM by name.

This command boots the microVM and waits for SSH to become available.
Once started, you can connect to the VM using 'vmdev ssh'.

Examples:
  # Start a VM (headless, no GUI)
  vmdev start myvm

  # Start with QEMU GUI window
  vmdev start myvm --gui

  # Start and connect automatically
  vmdev start myvm && vmdev ssh myvm`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runStart(args[0], guiFlag)
	},
}

var guiFlag bool

func init() {
	startCmd.Flags().BoolVarP(&guiFlag, "gui", "g", false, "Start with QEMU GUI window")
}

func runStart(name string, gui bool) error {
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.VMNotFound(name)
	}

	if v.Status == types.StatusRunning {
		return errors.VMAlreadyRunning(name)
	}

	// Check if Nix is installed
	if err := errors.CheckNixInstalled(); err != nil {
		return err
	}

	// Start the VM with a spinner
	spinner := progress.NewSpinner(fmt.Sprintf("Starting VM %q...", name))
	spinner.Start()

	// Start the VM
	if err := v.Start(gui); err != nil {
		spinner.Stop()
		return errors.OperationFailed("starting VM", err)
	}

	// Wait for SSH to be available using progress spinner
	if err := v.WaitForSSHWithProgress(30 * time.Second); err != nil {
		spinner.Stop()
		return errors.OperationFailed("waiting for SSH", err)
	}

	spinner.Stop()
	output.Successf("VM %q started successfully!\n", name)
	return nil
}

// ============ STOP COMMAND ============

var stopFlags struct {
	force bool
}

var stopCmd = &cobra.Command{
	Use:   "stop <name>",
	Short: "Stop a running microVM",
	Long: `Stop a running microVM gracefully or forcefully.

The --force flag performs an immediate shutdown without graceful shutdown.
Use --force only if the VM is unresponsive.

Examples:
  # Gracefully stop a VM (default)
  vmdev stop myvm

  # Forcefully stop a VM
  vmdev stop myvm --force`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runStop(args[0], stopFlags.force)
	},
}

func init() {
	stopCmd.Flags().BoolVar(&stopFlags.force, "force", false, "Force stop the VM")
}

func runStop(name string, force bool) error {
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.VMNotFound(name)
	}

	if v.Status != types.StatusRunning {
		return errors.VMNotRunning(name)
	}

	output.Infof("Stopping VM %q...\n", name)

	if err := v.Stop(force); err != nil {
		return errors.OperationFailed("stopping VM", err)
	}

	output.Successf("VM %q stopped successfully!\n", name)
	return nil
}

// ============ DELETE COMMAND ============

var deleteFlags struct {
	force bool
}

var deleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a microVM and its configuration",
	Long: `Delete a microVM and all associated configuration.

This command will:
  - Stop the VM if running
  - Remove all VM configuration files
  - Remove the VM build artifacts

Note: The shared projects directory (~/projects) is NOT deleted.

Examples:
  # Delete a VM (with confirmation prompt)
  vmdev delete myvm

  # Delete without confirmation
  vmdev delete myvm --force`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runDelete(args[0], deleteFlags.force)
	},
}

func init() {
	deleteCmd.Flags().BoolVar(&deleteFlags.force, "force", false, "Force delete without confirmation")
}

func runDelete(name string, force bool) error {
	if !force {
		fmt.Printf("Are you sure you want to delete VM %q? (y/N): ", name)
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			return nil
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.VMNotFound(name)
	}

	// Stop if running
	if v.Status == types.StatusRunning {
		output.Infoln("VM is running, stopping first...")
		if err := v.Stop(true); err != nil {
			return errors.OperationFailed("stopping VM", err)
		}
	}

	// Delete
	output.Infof("Deleting VM %q...\n", name)
	if err := v.Delete(); err != nil {
		return errors.OperationFailed("deleting VM", err)
	}

	output.Successf("VM %q deleted successfully!\n", name)
	return nil
}

// ============ SSH COMMAND ============

var sshCmd = &cobra.Command{
	Use:   "ssh <name>",
	Short: "SSH into a running microVM",
	Long: `Open an SSH connection to a running microVM.

This command connects to the VM via SSH using the configured username
and port. The VM must be running before using this command.

Examples:
  # Connect to a VM
  vmdev ssh myvm`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSSH(args[0])
	},
}

func runSSH(name string) error {
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.VMNotFound(name)
	}

	if v.Status != types.StatusRunning {
		return errors.VMNotRunning(name)
	}

	return v.SSH()
}

// ============ UPDATE COMMAND ============

var updateFlags struct {
	rollback bool
}

var updateCmd = &cobra.Command{
	Use:   "update <name>",
	Short: "Update packages in a VM",
	Long: `Update packages in a VM without rebuilding the entire VM.

This command:
1. Runs 'nix flake update' to fetch the latest package versions
2. If the VM is running, applies updates via 'nixos-rebuild switch'
3. Shows the update status

Examples:
  vmdev update myvm
  vmdev update myvm --rollback`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runUpdate(args[0], updateFlags.rollback)
	},
}

func init() {
	updateCmd.Flags().BoolVar(&updateFlags.rollback, "rollback", false, "Rollback to previous generation if update fails")
}

func runUpdate(name string, rollback bool) error {
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.VMNotFound(name)
	}

	vmDir := v.Dir

	// Check if Nix is installed
	if err := errors.CheckNixInstalled(); err != nil {
		return err
	}

	isRunning := v.Status == types.StatusRunning

	// Show update status
	output.Infof("Updating VM %q...\n", name)
	if isRunning {
		output.Infoln("VM is running - will apply system updates")
	} else {
		output.Infoln("VM is stopped - will only update flake inputs")
	}

	// Step 1: Run nix flake update
	output.Infof("[1/2] Running %s...\n", output.Highlight("nix flake update"))

	spinner := progress.NewSpinner("Updating flake inputs...")
	spinner.Start()

	flakeUpdateCmd := exec.Command("nix", "flake", "update")
	flakeUpdateCmd.Dir = vmDir
	flakeUpdateCmd.Stdout = os.Stdout
	flakeUpdateCmd.Stderr = os.Stderr

	if err := flakeUpdateCmd.Run(); err != nil {
		spinner.Stop()
		if rollback {
			output.Warningln("Update failed, rolling back...")
			if err := runRollback(vmDir); err != nil {
				return errors.OperationFailed("rolling back", err)
			}
			output.Successln("Rollback completed successfully")
		}
		return errors.NixCommandFailed("nix flake update", err)
	}

	spinner.Stop()
	output.Successf("Flake update completed\n")

	// Step 2: If VM is running, apply system updates
	if isRunning {
		output.Infof("[2/2] Running %s...\n", output.Highlight("nixos-rebuild switch"))

		spinner = progress.NewSpinner("Applying system updates (this may take a few minutes)...")
		spinner.Start()

		nixosRebuildCmd := exec.Command("sudo", "nixos-rebuild", "switch", "--flake", ".#vm")
		nixosRebuildCmd.Dir = vmDir
		nixosRebuildCmd.Stdout = os.Stdout
		nixosRebuildCmd.Stderr = os.Stderr

		if err := nixosRebuildCmd.Run(); err != nil {
			spinner.Stop()
			if rollback {
				output.Warningln("Update failed, rolling back...")
				if err := runRollback(vmDir); err != nil {
					return errors.OperationFailed("rolling back", err)
				}
				output.Successln("Rollback completed successfully")
			}
			return errors.NixCommandFailed("nixos-rebuild switch", err)
		}

		spinner.Stop()
		output.Successf("System update applied successfully\n")
	} else {
		output.Infof("[2/2] %s\n", output.Warning("VM is not running - skipping system update"))
	}

	// Show final status
	output.Successf("VM %q updated successfully!\n", name)
	if !isRunning {
		output.Infof("Start the VM with ")
		output.Highlightf("vmdev start %s", name)
		output.Infof(" to use updated packages\n")
	}

	return nil
}

func runRollback(vmDir string) error {
	// Rollback using nix flake rollback
	cmd := exec.Command("nix", "flake", "rollback")
	cmd.Dir = vmDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ============ REBUILD COMMAND ============

var rebuildCmd = &cobra.Command{
	Use:   "rebuild <name>",
	Short: "Rebuild a VM from scratch",
	Long: `Rebuild a VM from scratch while preserving user data.

This command will:
1. Stop the VM if running
2. Backup the current VM config to config.yaml.bak
3. Remove old Nix build artifacts
4. Regenerate flake.nix and configuration.nix
5. Build the VM using Nix

User data in ~/projects is preserved during rebuild.

Examples:
  vmdev rebuild myvm`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runRebuild(args[0])
	},
}

func runRebuild(name string) error {
	// Load global config
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	// Get the VM
	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.VMNotFound(name)
	}

	// Step 1: Stop VM if running
	if v.Status == types.StatusRunning {
		output.Infof("[1/6] Stopping VM %q...\n", name)
		if err := v.Stop(true); err != nil {
			return errors.OperationFailed("stopping VM", err)
		}
		output.Successf("VM stopped\n")
	} else {
		output.Infof("[1/6] VM is not running, skipping stop\n")
	}

	// Step 2: Backup config
	output.Infof("[2/6] Backing up VM config...\n")
	backupPath := filepath.Join(v.Dir, "vm.yaml.bak")
	if err := copyFile(filepath.Join(v.Dir, "vm.yaml"), backupPath); err != nil {
		return errors.OperationFailed("backing up config", err)
	}
	output.Successf("Config backed up to vm.yaml.bak\n")

	// Step 3: Remove old Nix build artifacts
	output.Infof("[3/6] Removing old build artifacts...\n")
	if err := removeNixArtifacts(v.Dir); err != nil {
		return errors.OperationFailed("removing build artifacts", err)
	}
	output.Successf("Build artifacts removed\n")

	// Step 4: Regenerate flake.nix and configuration.nix
	output.Infof("[4/6] Regenerating Nix configurations...\n")
	if err := v.GenerateFlake(); err != nil {
		return errors.OperationFailed("generating flake.nix", err)
	}
	if err := v.GenerateConfig(); err != nil {
		return errors.OperationFailed("generating configuration.nix", err)
	}
	output.Successf("Nix configurations regenerated\n")

	// Step 5: Build the VM
	output.Infof("[5/6] Building VM (this may take a few minutes)...\n")
	if err := buildVM(v.Dir); err != nil {
		return errors.OperationFailed("building VM", err)
	}
	output.Successf("VM built successfully\n")

	// Step 6: Show completion message
	output.Infof("[6/6] VM rebuild complete!\n")
	output.Successf("VM %q rebuilt successfully!\n", name)
	output.Infof("  Run ")
	output.BoldHighlightf("vmdev start %s", name)
	output.Infof(" to start the VM\n")

	return nil
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

// removeNixArtifacts removes Nix build artifacts from the VM directory
func removeNixArtifacts(vmDir string) error {
	// Remove result symlink if it exists
	resultLink := filepath.Join(vmDir, "result")
	if _, err := os.Lstat(resultLink); err == nil {
		if err := os.Remove(resultLink); err != nil {
			return err
		}
	}

	// Remove .nix-profile directory if it exists
	nixProfile := filepath.Join(vmDir, ".nix-profile")
	if _, err := os.Stat(nixProfile); err == nil {
		if err := os.RemoveAll(nixProfile); err != nil {
			return err
		}
	}

	// Note: We don't remove the shared projects directory (~/projects)
	// as that contains user data that should be preserved

	return nil
}

// copyDir copies a directory recursively from src to dst
func copyDir(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	if !srcInfo.IsDir() {
		return fmt.Errorf("source is not a directory: %s", src)
	}

	// Create destination directory
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			// Copy file
			data, err := os.ReadFile(srcPath)
			if err != nil {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if err := os.WriteFile(dstPath, data, info.Mode()); err != nil {
				return err
			}
		}
	}

	return nil
}

// ============ PERSIST-CLAUDE COMMAND ============

var persistClaudeCmd = &cobra.Command{
	Use:   "persist-claude <name>",
	Short: "Save VM's Claude config changes to host",
	Long: `Save the Claude configuration from a VM back to the host.

This command copies the VM's Claude configuration (~/claude/) back to the
original source directory on the host. This is useful when you've made
changes in the VM that you want to persist.

Note: This only works with VMs that were created with copy-based Claude
configuration (the default behavior). VMs using --claude-mount cannot
persist changes since they share the host's directory directly.

Examples:
  # Persist Claude config changes from a VM
  vmdev persist-claude myvm`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runPersistClaude(args[0])
	},
}

func runPersistClaude(name string) error {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	// Get the VM
	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.VMNotFound(name)
	}

	// Check if VM has Claude config
	if v.Config.Claude == nil {
		return fmt.Errorf("VM %q does not have a Claude configuration", name)
	}

	// Check if it's copy mode
	if v.Config.Claude.Mode != "copy" {
		return fmt.Errorf("VM %q was created with mount mode (--claude-mount), not copy mode. Changes are already on the host", name)
	}

	// Check if we have an original source path
	if v.Config.Claude.OriginalSource == "" {
		return fmt.Errorf("VM %q does not have an original source path to persist to", name)
	}

	// The VM's Claude config is stored at <vmDir>/claude
	vmClaudePath := filepath.Join(v.Dir, "claude")

	// Check if the VM's claude directory exists
	if _, err := os.Stat(vmClaudePath); os.IsNotExist(err) {
		return fmt.Errorf("VM %q does not have a Claude config directory in the VM storage", name)
	}

	// Copy from VM's claude directory back to original source
	output.Infof("Persisting Claude config from VM %q to host...\n", name)
	output.Infof("  Source:      %s\n", vmClaudePath)
	output.Infof("  Destination: %s\n", v.Config.Claude.OriginalSource)

	// Copy the directory
	if err := copyDir(vmClaudePath, v.Config.Claude.OriginalSource); err != nil {
		return fmt.Errorf("failed to persist Claude config: %w", err)
	}

	output.Successf("Claude config from VM %q persisted to %s\n", name, v.Config.Claude.OriginalSource)
	return nil
}
