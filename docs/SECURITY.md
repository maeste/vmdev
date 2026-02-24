# Security Model and Practices

This document describes the security model of vmdev, how secrets are handled, and guidelines for responsible disclosure.

## Security Overview

vmdev manages NixOS-based microVMs for development environments. The security model focuses on:

1. Isolation - VMs are isolated from the host system
2. Access Control - SSH key-based authentication only
3. Secrets Management - Secure handling of sensitive data
4. Minimal Attack Surface - Disabled unnecessary services

## Threat Model

### Trusted Components

- **Host System**: The machine running vmdev and hosting the VMs
- **vmdev CLI**: The vmdev binary and its configuration
- **Nix/NixOS**: The Nix package manager and OS configuration

### Untrusted Components

- **VM Internals**: Code running inside the VM
- **Network Traffic**: Traffic to/from VMs
- **User Code**: Code developed inside VMs

### Attack Vectors

1. **VM Escape**: Attacker escapes VM isolation to access host
2. **Network Attacks**: Malicious traffic to/from VMs
3. **Secret Exposure**: Credentials leaked from VMs or config
4. **Supply Chain**: Compromised Nix packages or templates

## Isolation Model

### VM Isolation

VMs run as QEMU/KVM microVMs with:

- **Network Isolation**: VMs use a virtual bridge (br0)
- **Filesystem Isolation**: Separate filesystem from host
- **Process Isolation**: Separate PID namespace

### Network Configuration

```nix
# Default network configuration
microvm = {
  interfaces = [
    {
      type = "virtio";
      bridge = "br0";
    }
  ];
};

# Firewall disabled inside VM (microVM pattern)
networking.firewall.enable = false;
```

**Note**: The firewall is disabled inside VMs as microVMs rely on host-level isolation.

### Filesystem Isolation

```
Host System                  VM
~/.vmdev/vms/<name>/   ←→   / (root filesystem)
~/.vmdev/templates/    ←→   /nix/store (read-only)
~/projects/            ←→   /projects (shared, user-controlled)
```

The shared `~/projects` directory is the only filesystem shared between host and VM.

## Secrets Handling

### API Keys and Credentials

vmdev stores sensitive configuration in:

- `~/.vmdev/config.yaml` - Global config (should not contain secrets)
- `~/.vmdev/secrets/` - Encrypted secrets directory
- `~/.vmdev/vms/<name>/vm.yaml` - Per-VM config (should not contain secrets)

### Secrets Directory

```
~/.vmdev/secrets/
├── api-keys/
│   ├── openai.key
│   └── anthropic.key
└── ssh/
    └── vmdev_key
```

### Best Practices for Secrets

1. **Never commit secrets to version control**
2. **Use environment variables for API keys**
3. **Store SSH keys in ~/.ssh/, not in vmdev directories**
4. **Use separate credentials per VM when possible**

### API Key Handling

```go
// In AI provider templates, load API keys from environment
apiKey := os.Getenv("ANTHROPIC_API_KEY")
if apiKey == "" {
    // Load from file
    apiKeyBytes, _ := os.ReadFile(filepath.Join(secretsPath, "api-keys", "anthropic.key"))
    apiKey = string(apiKeyBytes)
}
```

## SSH Security

### Authentication

SSH access to VMs uses key-based authentication only:

```nix
services.openssh = {
  enable = true;
  settings = {
    PermitRootLogin = "yes";
    PasswordAuthentication = false;
  };
};
```

### Key Management

1. **Generate SSH keys**:
   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/vmdev_key
   ```

2. **Add public key to VM** (automatic in templates):
   ```nix
   users.users.root = {
     openssh.authorizedKeys.keys = [
       "ssh-ed25519 AAAAC3... user@host"
     ];
   };
   ```

3. **Connect with specific key**:
   ```bash
   ssh -i ~/.ssh/vmdev_key -p <port> root@localhost
   ```

### SSH Hardening Recommendations

For production use, consider adding:

```nix
services.openssh = {
  enable = true;
  settings = {
    # Disable root login in production
    PermitRootLogin = "no";
    # Disable password authentication
    PasswordAuthentication = false;
    # Use strong ciphers
    Ciphers = "chacha20-poly1305@openssh.com,aes256-gcm@openssh.com";
    # Disable empty passwords
    PermitEmptyPasswords = "no";
  };
};
```

## Network Security

### Default Configuration

- Firewall disabled inside VMs
- NAT-based networking via host bridge
- No port forwarding by default

### Securing VM Networking

1. **Use VPN**: Connect VMs to a VPN for additional isolation
2. **Restrict Bridge**: Limit bridge network access
3. **Use Host-Only Networking**: For fully isolated networks

```nix
# More restrictive network (requires additional setup)
microvm = {
  interfaces = [
    {
      type = "virtio";
      # Use host-only network
      bridge = "virbr0";
    }
  ];
  # Disable networking entirely if not needed
  # volumes = [];  # No network volumes
};
```

## Supply Chain Security

### Nix Package Verification

Nix uses cryptographic verification for packages:

1. ** Nixpkgs checksums**: All packages verified via SHA256
2. **Flake inputs**: Pinned to specific revisions
3. **Reproducible builds**: Same input = same output

### Template Security

When using third-party templates:

1. **Review template code** before use
2. **Verify template sources** - use trusted repositories
3. **Check for secrets** - ensure no hardcoded credentials

## Data at Rest

### Configuration Files

| File | Contains | Protection |
|------|----------|------------|
| `~/.vmdev/config.yaml` | Paths, defaults | User-only permissions |
| `~/.vmdev/vms/*/vm.yaml` | VM config | User-only permissions |
| `~/.vmdev/secrets/` | API keys, keys | Encrypted (user responsibility) |
| `~/projects/` | User code | User-controlled |

### File Permissions

vmdev sets appropriate permissions:

```go
// Config directory
os.MkdirAll(configDir, 0755)

// VM directory
os.MkdirAll(vmDir, 0755)

// Config file
os.WriteFile(configPath, data, 0600)
```

## Security Best Practices

### For Users

1. **Keep vmdev updated**: Regular updates include security fixes
2. **Use strong SSH keys**: Ed25519 or RSA-4096
3. **Don't store secrets in VM configs**: Use environment variables
4. **Review VM configurations**: Understand what services are enabled
5. **Limit shared directories**: Only share what's necessary
6. **Use separate VMs for untrusted code**: Isolate development environments

### For Developers

1. **Validate all inputs**: Don't trust user-provided VM names, paths
2. **Use parameterized commands**: Avoid shell injection
3. **Log securely**: Don't log sensitive data
4. **Handle errors properly**: Don't expose internal details to users
5. **Test security features**: Include security tests in test suite

## Reporting Security Issues

### Responsible Disclosure

If you discover a security vulnerability in vmdev:

1. **Don't open a public issue**
2. **Email the maintainer** directly
3. **Provide details**:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (optional)

4. **Allow time for fix** before disclosure

### What to Report

- VM escape vulnerabilities
- Secret exposure risks
- Authentication bypasses
- Injection vulnerabilities
- Information disclosure issues

### Response Timeline

- **Acknowledgment**: Within 48 hours
- **Initial Assessment**: Within 7 days
- **Fix Timeline**: Depending on severity
  - Critical: 24-72 hours
  - High: 1-2 weeks
  - Medium: 2-4 weeks
  - Low: Next release

## Security Checklist

Before deploying VMs in production:

- [ ] SSH keys are strong (Ed25519 or RSA-4096)
- [ ] No sensitive data in VM configs
- [ ] API keys loaded from environment, not files
- [ ] Network access is appropriately restricted
- [ ] VM isolation is understood and acceptable
- [ ] Host system is secured
- [ ] Regular updates applied to vmdev
- [ ] Nix packages are from trusted sources
- [ ] Logs don't contain sensitive information
- [ ] Backups don't include secrets

## Related Documentation

- [ARCHITECTURE.md](ARCHITECTURE.md) - System architecture
- [TEMPLATES.md](TEMPLATES.md) - Template development
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contributing guidelines
