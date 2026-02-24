# AI Provider Template: Claude Sonnet 4
# Configures Claude Code with Anthropic's Claude Sonnet model
{ pkgs, lib, config, ... }:

let
  # Read API key from secrets directory
  # This path should be adjusted based on actual host location
  anthropicKeyPath = "/home/stefano/.vmdev/secrets/anthropic.key";
  
  # Check if key exists, otherwise use placeholder
  anthropicKey = 
    if builtins.pathExists anthropicKeyPath
    then builtins.readFile anthropicKeyPath
    else "sk-ant-PLACEHOLDER_KEY_NOT_FOUND";
in
{
  # Install Claude Code
  # Note: This assumes claude-code is available in nixpkgs or as a custom package
  # You may need to package it yourself or use a different installation method
  environment.systemPackages = with pkgs; [
    # claude-code  # Uncomment when available
    
    # Placeholder: Install dependencies Claude Code might need
    git
    curl
    nodejs_20  # Claude Code might need Node.js
  ];
  
  # Claude Code main configuration
  environment.etc."claude-code/config.json".text = builtins.toJSON {
    provider = "anthropic";
    model = "claude-sonnet-4-20250514";
    apiKey = lib.strings.trim anthropicKey;
    
    features = {
      artifacts = true;
      multimodal = true;
      streaming = true;
    };
    
    limits = {
      maxTokens = 8192;
      temperature = 0.7;
    };
  };
  
  # MCP Server: Filesystem
  environment.etc."claude-code/mcp-servers/filesystem.json".text = builtins.toJSON {
    type = "stdio";
    command = "filesystem-mcp-server";
    args = [
      "--root"
      "/home/dev/projects"
      "--allowed-operations"
      "read,write,list"
    ];
  };
  
  # MCP Server: GitHub (read-only, no push)
  environment.etc."claude-code/mcp-servers/github.json".text = builtins.toJSON {
    type = "stdio";
    command = "github-mcp-server";
    args = [
      "--mode"
      "read-only"
      "--token-env"
      "GITHUB_TOKEN"
    ];
  };
  
  # Skills directory mount point
  # This will be configured per-VM to mount host skills
  systemd.tmpfiles.rules = [
    "L+ /home/dev/.claude-code/skills - - - - /mnt/skills"
  ];
  
  # Bash aliases for Claude Code
  programs.bash.shellAliases = {
    claude = "claude-code";
    cc = "claude-code";
    
    # Quick commands
    ccode = "claude-code code";
    chat = "claude-code chat";
  };
  
  # Environment variables for Claude Code
  environment.variables = {
    CLAUDE_PROVIDER = "anthropic";
    CLAUDE_MODEL = "claude-sonnet-4";
  };
  
  # Welcome message mentioning Claude
  environment.etc."claude-welcome".text = ''
    🤖 Claude Code (Anthropic Sonnet 4)
    ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
    Model:  claude-sonnet-4-20250514
    API:    Anthropic
    MCP:    filesystem, github (read-only)
    Skills: Available in ~/.claude-code/skills
    
    Commands:
      claude        Start Claude Code
      claude chat   Interactive chat mode
      claude code   Code generation mode
    
    Note: This VM uses Claude Sonnet for fast, balanced performance.
  '';
}
