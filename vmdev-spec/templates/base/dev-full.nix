# Base Template: Full Development Environment
# This template provides a complete development environment with all essential tools
{ pkgs, lib, config, ... }:

{
  # Essential development packages
  environment.systemPackages = with pkgs; [
    # Version control
    git
    git-lfs
    
    # Network tools
    curl
    wget
    
    # Text editors
    vim
    nano
    
    # System utilities
    htop
    tree
    file
    unzip
    
    # Development tools
    jq              # JSON processor
    yq              # YAML processor
    ripgrep         # Fast grep
    fd              # Fast find
    
    # Terminal multiplexer
    zellij
    
    # Stefano's tools
    backlog         # Assuming this is available in nixpkgs or custom
  ];
  
  # User configuration
  users.users.dev = {
    isNormalUser = true;
    home = "/home/dev";
    shell = pkgs.bash;
    extraGroups = [ "wheel" ];
    
    # SSH key will be set by VM-specific config
  };
  
  # SSH server configuration
  services.openssh = {
    enable = true;
    settings = {
      PasswordAuthentication = false;
      PermitRootLogin = "no";
      X11Forwarding = false;
    };
  };
  
  # Git configuration (local only, no remote push)
  programs.git = {
    enable = true;
    config = {
      user = {
        name = "Stefano";
        email = "stefano@local.vm";
      };
      
      # Block all remote push operations
      url."".pushInsteadOf = [
        "https://github.com/"
        "git@github.com:"
        "https://gitlab.com/"
        "git@gitlab.com:"
        "https://bitbucket.org/"
        "git@bitbucket.org:"
      ];
      
      # Useful defaults
      init.defaultBranch = "main";
      pull.rebase = false;
      core.editor = "vim";
    };
  };
  
  # Git hooks template (blocks push)
  environment.etc."git-templates/hooks/pre-push".source = pkgs.writeScript "pre-push" ''
    #!/bin/sh
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "❌ ERROR: Remote push is disabled in this VM"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo ""
    echo "Please commit your changes locally, then:"
    echo "  1. Exit this VM"
    echo "  2. Push from the host system"
    echo ""
    echo "Your local commits are safe in the shared project folder."
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    exit 1
  '';
  
  # Apply git template to all repos
  programs.git.config.init.templateDir = "/etc/git-templates";
  
  # Bash configuration
  programs.bash = {
    enableCompletion = true;
    
    # Auto-start Zellij on SSH login
    interactiveShellInit = ''
      # Start Zellij if:
      # 1. We're in an SSH session
      # 2. Zellij is not already running
      # 3. Auto-start is not disabled
      if [[ -n "$SSH_CONNECTION" ]] && [[ -z "$ZELLIJ" ]] && [[ "$VMDEV_NO_ZELLIJ" != "1" ]]; then
        # Change to projects directory
        cd /home/dev/projects 2>/dev/null || true
        
        # Start Zellij with default layout
        exec zellij attach -c default
      fi
    '';
    
    # Useful aliases
    shellAliases = {
      ll = "ls -lah";
      la = "ls -A";
      l = "ls -CF";
      
      # Git aliases (for local operations)
      gs = "git status";
      ga = "git add";
      gc = "git commit";
      gd = "git diff";
      gl = "git log --oneline --graph --decorate";
      
      # Quick navigation
      proj = "cd /home/dev/projects";
      
      # Remind about push block
      gpush = "echo 'Git push is blocked in VM. Push from host instead.'";
    };
  };
  
  # Environment variables
  environment.variables = {
    EDITOR = "vim";
    VISUAL = "vim";
  };
  
  # Welcome message on login
  environment.etc."motd".text = ''
    ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
    Welcome to your vmdev development environment
    ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
    
    📁 Projects: /home/dev/projects (shared with host)
    🔒 Git push: Blocked (commit locally, push from host)
    
    Type 'exit' to disconnect (VM keeps running)
    ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  '';
  
  # Shared folder mount point (configured per-VM)
  fileSystems."/home/dev/projects" = {
    device = "projects";
    fsType = "virtiofs";
    options = [ "rw" ];
  };
  
  # Timezone and locale
  time.timeZone = "Europe/Rome";
  i18n.defaultLocale = "en_US.UTF-8";
  
  # Enable nix command and flakes
  nix.settings.experimental-features = [ "nix-command" "flakes" ];
}
