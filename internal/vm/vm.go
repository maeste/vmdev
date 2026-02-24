package vm

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"text/template"
	"time"

	"github.com/user/vmdev/internal/errors"
	"github.com/user/vmdev/internal/progress"
	"github.com/user/vmdev/internal/secrets"
	"github.com/user/vmdev/pkg/types"
)

// Config wraps VMConfig for internal use
type Config = types.VMConfig

// Info contains runtime information about a VM
type Info struct {
	Config *types.VMConfig
	Status types.VMStatus
	PID    int
}

// VM represents a virtual machine instance.
type VM struct {
	Config      *types.VMConfig
	Dir         string
	Status      types.VMStatus
	Secrets     *secrets.Secrets
	SkillsPath  string
}

// New creates a new VM instance.
func New(cfg *types.VMConfig, globalCfg *types.GlobalConfig) *VM {
	return &VM{
		Config:     cfg,
		Dir:        filepath.Join(globalCfg.Paths.VMs, cfg.Name),
		SkillsPath: globalCfg.Paths.Skills,
	}
}

// Get loads an existing VM by name.
func Get(globalCfg *types.GlobalConfig, name string) (*VM, error) {
	vmDir := filepath.Join(globalCfg.Paths.VMs, name)
	configPath := filepath.Join(vmDir, "vm.yaml")

	if _, err := os.Stat(vmDir); os.IsNotExist(err) {
		return nil, errors.VMNotFound(name)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, errors.OperationFailed("reading VM config", err)
	}

	var cfg types.VMConfig
	if err := types.YAMLUnmarshal(data, &cfg); err != nil {
		return nil, errors.OperationFailed("parsing VM config", err)
	}

	vm := &VM{
		Config:     &cfg,
		Dir:        vmDir,
		SkillsPath: globalCfg.Paths.Skills,
	}

	// Check running status
	status, err := vm.checkRunning()
	if err == nil {
		vm.Status = status
	}

	return vm, nil
}

// List returns all VMs.
func List(globalCfg *types.GlobalConfig) ([]*Info, error) {
	vmDir := globalCfg.Paths.VMs

	entries, err := os.ReadDir(vmDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Info{}, nil
		}
		return nil, errors.OperationFailed("reading VM directory", err)
	}

	var vms []*Info
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()
		vm, err := Get(globalCfg, name)
		if err != nil {
			continue // Skip invalid VMs
		}

		status := types.StatusStopped
		if vm.Status != "" {
			status = vm.Status
		} else {
			// Check if running
			running, _ := vm.checkRunning()
			if running == types.StatusRunning {
				status = types.StatusRunning
			}
		}

		vms = append(vms, &Info{
			Config: vm.Config,
			Status: status,
		})
	}

	// Sort by name
	sort.Slice(vms, func(i, j int) bool {
		return vms[i].Config.Name < vms[j].Config.Name
	})

	return vms, nil
}

// Status returns the current status of the VM
var Status types.VMStatus

func (v *VM) checkRunning() (types.VMStatus, error) {
	// Check if the VM process is running
	// For now, check if any microvm process exists
	// A more sophisticated check would look at the PID file or QEMU process
	cmd := exec.Command("pgrep", "-f", "qemu.*"+v.Config.Name)
	if err := cmd.Run(); err == nil {
		return types.StatusRunning, nil
	}
	return types.StatusStopped, nil
}

// Create creates the VM directory structure and configuration.
func (v *VM) Create() error {
	if err := os.MkdirAll(v.Dir, 0755); err != nil {
		return errors.OperationFailed("creating VM directory", err)
	}

	if err := v.GenerateFlake(); err != nil {
		return errors.OperationFailed("generating flake", err)
	}

	if err := v.GenerateConfig(); err != nil {
		return errors.OperationFailed("generating configuration", err)
	}

	if err := v.SaveConfig(); err != nil {
		return errors.OperationFailed("saving VM config", err)
	}

	return nil
}

// Delete removes the VM directory and all its contents.
func (v *VM) Delete() error {
	if err := os.RemoveAll(v.Dir); err != nil {
		return errors.OperationFailed("deleting VM", err)
	}
	return nil
}

// Exists checks if the VM directory exists.
func (v *VM) Exists() bool {
	_, err := os.Stat(v.Dir)
	return err == nil
}

// LoadSecrets loads secrets for this VM from the global and per-VM secrets directories.
// This should be called before Create() or GenerateConfig() if secrets are needed.
func (v *VM) LoadSecrets(globalCfg *types.GlobalConfig) error {
	s, err := secrets.Load(globalCfg, v.Config.Name)
	if err != nil {
		return err
	}
	v.Secrets = s
	return nil
}

// Start starts the VM.
func (v *VM) Start(gui bool) error {
	if !v.Exists() {
		return errors.VMNotFound(v.Config.Name)
	}

	// Check if already running
	status, _ := v.checkRunning()
	if status == types.StatusRunning {
		return nil // Already running
	}

	// Build QEMU args based on gui flag
	// If gui is false, use -serial null to avoid terminal escape sequences
	// -nographic causes VT100 escape sequences to be sent to stdout
	var qemuArgs []string
	if !gui {
		qemuArgs = []string{"-serial", "null", "-display", "none"}
	}

	// Run nix run to start the microvm
	// Use append to handle both empty and non-empty qemuArgs
	runArgs := []string{"nix", "run", ".#nixosConfigurations.vm.config.system.build.vm", "--"}
	runArgs = append(runArgs, qemuArgs...)
	cmd := exec.Command(runArgs[0], runArgs[1:]...)
	cmd.Dir = v.Dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Set QEMU_NET_OPTS for port forwarding (SSH access)
	// This maps host port SSHPort to guest port 22
	if v.Config.SSHPort > 0 {
		env := fmt.Sprintf("hostfwd=tcp::%d-:22", v.Config.SSHPort)
		cmd.Env = append(os.Environ(), fmt.Sprintf("QEMU_NET_OPTS=%s", env))
	}

	if err := cmd.Start(); err != nil {
		return errors.OperationFailed("starting VM", err)
	}

	// Store PID (we'd need to track this properly)
	// For now, just return success
	return nil
}

// Stop stops the VM.
func (v *VM) Stop(force bool) error {
	// Try graceful shutdown first via SSH (not implemented - requires proper setup)
	if !force {
		// TODO: Implement graceful shutdown via SSH
		// This would require proper port forwarding setup
		// For now, just kill the process
	}

	// Find and kill the VM process
	cmd := exec.Command("pkill", "-f", "qemu.*"+v.Config.Name)
	if err := cmd.Run(); err != nil {
		return errors.OperationFailed("stopping VM", err)
	}

	return nil
}

// WaitForSSH waits for SSH to become available.
func (v *VM) WaitForSSH(timeout time.Duration) error {
	port := v.Config.SSHPort
	if port == 0 {
		port = 22 // Default SSH port
	}

	addr := fmt.Sprintf("localhost:%d", port)
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return errors.OperationFailed("waiting for SSH", fmt.Errorf("timeout after %v", timeout))
}

// WaitForSSHWithProgress waits for SSH with a progress spinner
func (v *VM) WaitForSSHWithProgress(timeout time.Duration) error {
	port := v.Config.SSHPort
	if port == 0 {
		port = 22 // Default SSH port
	}

	addr := fmt.Sprintf("localhost:%d", port)
	deadline := time.Now().Add(timeout)

	spinner := progress.NewSpinner("Waiting for VM to be ready...")
	spinner.Start()

	for time.Now().Before(deadline) {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			conn.Close()
			spinner.Stop()
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	spinner.Stop()
	return errors.OperationFailed("waiting for SSH", fmt.Errorf("timeout after %v", timeout))
}

// SSH opens an SSH connection to the VM.
func (v *VM) SSH() error {
	port := v.Config.SSHPort
	if port == 0 {
		port = 22
	}

	cmd := exec.Command("ssh", "-o", "StrictHostKeyChecking=no", "-t",
		"-p", fmt.Sprintf("%d", port),
		"root@localhost")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

// GenerateFlake generates the flake.nix file.
func (v *VM) GenerateFlake() error {
	tmpl, err := template.New("flake").Parse(flakeTemplate)
	if err != nil {
		return errors.OperationFailed("parsing flake template", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, v.Config); err != nil {
		return errors.OperationFailed("executing flake template", err)
	}

	path := filepath.Join(v.Dir, "flake.nix")
	return os.WriteFile(path, buf.Bytes(), 0644)
}

// GenerateConfig generates the configuration.nix file.
func (v *VM) GenerateConfig() error {
	tmpl, err := template.New("config").Parse(configTemplate)
	if err != nil {
		return errors.OperationFailed("parsing config template", err)
	}

	// Prepare environment variables from secrets
	envVars := make(map[string]string)
	if v.Secrets != nil {
		envVars = v.Secrets.GetEnvironmentVars()
	}

	// Check if there's a Claude share config
	var claudeSharePath string
	var claudeShareMountPoint string
	if v.Config.Claude != nil && v.Config.Claude.Source != "" {
		claudeSharePath = v.Config.Claude.Source
		claudeShareMountPoint = "/home/dev/.claude"
	}

	type configData struct {
		Name                 string
		VCPUs                int
		Memory               int
		SSHPort              int
		Runtimes             []string
		AIProvider           string
		EnvVars              map[string]string
		HasAnthropic         bool
		HasOpenAI            bool
		HasGitHub            bool
		SkillsPath           string
		Skills               []string
		Shares               []types.ShareConfig
		HasShares            bool
		ClaudeSharePath      string
		ClaudeShareMountPoint string
		HasClaudeShare       bool
		SSHAuthorizedKeys    []string
		HasSSHAuthorizedKeys bool
	}

	data := configData{
		Name:                  v.Config.Name,
		VCPUs:                 v.Config.VCPUs,
		Memory:                v.Config.Memory,
		SSHPort:               v.Config.SSHPort,
		Runtimes:              v.Config.Runtimes,
		AIProvider:            v.Config.AIProvider,
		EnvVars:               envVars,
		HasAnthropic:          envVars["ANTHROPIC_API_KEY"] != "",
		HasOpenAI:             envVars["OPENAI_API_KEY"] != "",
		HasGitHub:             envVars["GITHUB_TOKEN"] != "",
		SkillsPath:            v.SkillsPath,
		Skills:                v.Config.Skills,
		Shares:                v.Config.Shares,
		HasShares:             len(v.Config.Shares) > 0,
		ClaudeSharePath:       claudeSharePath,
		ClaudeShareMountPoint: claudeShareMountPoint,
		HasClaudeShare:        claudeSharePath != "",
		SSHAuthorizedKeys:     v.Config.SSHAuthorizedKeys,
		HasSSHAuthorizedKeys:  len(v.Config.SSHAuthorizedKeys) > 0,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return errors.OperationFailed("executing config template", err)
	}

	path := filepath.Join(v.Dir, "configuration.nix")
	return os.WriteFile(path, buf.Bytes(), 0644)
}

// SaveConfig saves the VM configuration to disk.
func (v *VM) SaveConfig() error {
	data, err := types.YAMLMarshal(v.Config)
	if err != nil {
		return errors.OperationFailed("marshaling config", err)
	}

	path := filepath.Join(v.Dir, "vm.yaml")
	return os.WriteFile(path, data, 0644)
}

const flakeTemplate = `{
  description = "VM: {{.Name}}";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    microvm.url = "github:astro/microvm.nix";
    microvm.inputs.nixpkgs.follows = "nixpkgs";
  };

  outputs = { self, nixpkgs, microvm }: {
    nixosConfigurations.vm = nixpkgs.lib.nixosSystem {
      system = "x86_64-linux";
      modules = [
        microvm.nixosModules.microvm
        ./configuration.nix
      ];
    };
  };
}
`

const configTemplate = `# Configuration for VM: {{.Name}}

{ config, pkgs, ... }:

{
  # Basic system configuration
  boot.loader.grub.enable = false;
  boot.loader.systemd-boot.enable = true;

  # Network configuration
  networking.hostName = "{{.Name}}";
  networking.firewall.enable = false;

  # MicroVM configuration
  microvm = {
    mem = {{.Memory}};
    vcpu = {{.VCPUs}};
    hypervisor = "qemu";
    interfaces = [
      {
        id = "eth0";
        type = "user";
      }
    ];
    forwardPorts = [
      {
        from = "host";
        host.port = {{.SSHPort}};
        guest.port = 22;
      }
    ];
    {{- if or .SkillsPath .HasShares .HasClaudeShare}}
    shares = [
      {{- if .SkillsPath}}
      {
        source = "{{.SkillsPath}}";
        mountPoint = "/mnt/skills";
        tag = "skills";
        proto = "virtiofs";
      }
      {{- end}}
      {{- range $index, $share := .Shares}}
      {{- if $index}},{{end}}
      {
        source = "{{$share.Source}}";
        mountPoint = "{{$share.MountPoint}}";
        tag = "{{$share.Tag}}";
        proto = "{{$share.Proto}}";
        {{- if $share.ReadOnly}}
        readOnly = true;
        {{- end}}
      }
      {{- end}}
      {{- if .HasClaudeShare}}
      {{- if or .SkillsPath .HasShares}},{{end}}
      {
        source = "{{.ClaudeSharePath}}";
        mountPoint = "{{.ClaudeShareMountPoint}}";
        tag = "claude";
        proto = "virtiofs";
      }
      {{- end}}
    ];
    {{- end}}
  };

  # QEMU network options for port forwarding
  # This enables SSH access from host to guest
  # Also enables nix experimental features
  environment.sessionVariables = {
    QEMU_NET_OPTS = "hostfwd=tcp::{{.SSHPort}}-:22";
    NIX_CONFIG = "experimental-features = nix-command flakes";
  };

  # Users
  # Use hashed password: "" (empty) means no password required
  # To set a password, use: password = "$6$<salt>$<hash>";
  users.users.root = {
    openssh.authorizedKeys.keys = [
      {{- range .SSHAuthorizedKeys}}
      "{{.}}"
      {{- end}}
    ];
    password = "";
  };

  # Install runtimes
  environment.systemPackages = with pkgs; [
    # Base packages
    bash
    coreutils
    findutils
    gnugrep
    gawk

    # Node.js for Claude Code
    nodejs_20
    {{- range .Runtimes}}
    {{.}}
    {{- end}}
  ];

  # Claude Code installation on first login
  # This runs once when the user first logs in
  environment.shellInit = ''
    if [ ! -f /root/.claude-code-installed ]; then
      # Configure npm to use a local directory
      mkdir -p ~/.npm-global
      export PATH=~/.npm-global/bin:$PATH
      npm config set prefix ~/.npm-global 2>/dev/null || true

      # Install Claude Code using nix-shell
      nix-shell -p nodejs_20 --run "npm install -g @anthropic-ai/claude-code" 2>/dev/null || true

      # Create wrapper script that works on NixOS
      if [ -f ~/.npm-global/bin/claude ]; then
        cat > /usr/local/bin/claude << 'WRAPPER'
#!/bin/bash
# Claude Code wrapper for NixOS
# Finds node from nix environment and runs Claude
for dir in /nix/store/*nodejs*/bin; do
  if [ -d "$dir" ]; then
    export PATH="$dir:$PATH"
    break
  fi
done
export PATH="$HOME/.npm-global/bin:$PATH"
exec claude "$@"
WRAPPER
        chmod +x /usr/local/bin/claude
      fi

      # Mark as installed
      touch /root/.claude-code-installed
    fi

    # Always add npm-global to PATH
    export PATH=~/.npm-global/bin:$PATH
  '';

  # Enable SSH
  services.openssh = {
    enable = true;
    settings = {
      PermitRootLogin = "yes";
      PasswordAuthentication = false;
    };
  };

  # System locale
  i18n.defaultLocale = "en_US.UTF-8";

  # Timezone
  time.timeZone = "UTC";

  # Environment variables for API keys (set from secrets)
  {{- if or .HasAnthropic .HasOpenAI .HasGitHub}}
  environment.sessionVariables = {
    {{- if .HasAnthropic}}
    ANTHROPIC_API_KEY = "@ANTHROPIC_API_KEY@";
    {{- end}}
    {{- if .HasOpenAI}}
    OPENAI_API_KEY = "@OPENAI_API_KEY@";
    {{- end}}
    {{- if .HasGitHub}}
    GITHUB_TOKEN = "@GITHUB_TOKEN@";
    {{- end}}
  };
  {{- end}}

  # Create symlink for Claude Code skills
  {{- if .SkillsPath}}
  system.activationScripts.create-claude-skills-link = ''
    mkdir -p /root/.claude-code
    ln -sfn /mnt/skills /root/.claude-code/skills
  '';
  {{- end}}

  # Create symlink for Claude config
  {{- if .HasClaudeShare}}
  system.activationScripts.create-claude-config-link = ''
    mkdir -p /home/dev
    ln -sfn {{.ClaudeShareMountPoint}} /home/dev/.claude
  '';
  {{- end}}
}
`
