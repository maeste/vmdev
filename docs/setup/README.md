# Firecracker VM Setup - Phase 1 Complete

This directory contains the setup documentation and assets for running Firecracker microVMs.

## Components

### Kernel
- **Location**: `../../assets/kernel/vmlinux`
- **Version**: 6.1.155 (from Firecracker CI builds)
- **Documentation**: [kernel.md](kernel.md)

### Rootfs
- **Location**: `../../assets/rootfs/rootfs.squashfs`
- **OS**: Ubuntu Noble (24.04) minimal
- **Size**: 86MB compressed
- **User**: vmdev / vmdev
- **Documentation**: [rootfs.md](rootfs.md)

### Networking
- **Script**: `../../scripts/setup-networking.sh`
- **Configuration**: tap0 device, NAT via iptables
- **VM IP**: 10.0.0.2
- **Host IP**: 10.0.0.1
- **Documentation**: [networking.md](networking.md)

## Prerequisites

1. **Firecracker binary**: Already installed at `~/bin/firecracker`
2. **KVM support**: Required for running Firecracker
3. **Tools needed**:
   - `debootstrap`, `squashfs-tools` (for rootfs creation)
   - `iptables` (for NAT)
   - `iproute2` (for tap device)

## Quick Start

### 1. Setup Networking
```bash
sudo ./scripts/setup-networking.sh
```

### 2. Start a VM
```bash
# Using config file
firecracker --api-sock /tmp/fc.sock --config-file test-vm/config.json
```

### 3. Access VM
```bash
ssh vmdev@10.0.0.2
# Password: vmdev
```

## Directory Structure
```
vmdev/
├── assets/
│   ├── kernel/vmlinux        # Firecracker kernel
│   └── rootfs/rootfs.squashfs  # Ubuntu rootfs
├── scripts/
│   └── setup-networking.sh  # Network setup script
├── docs/setup/
│   ├── README.md             # This file
│   ├── kernel.md             # Kernel details
│   ├── rootfs.md             # Rootfs details
│   ├── networking.md          # Network setup
│   └── test-boot.md          # Boot test results
└── test-vm/
    └── config.json           # Test VM configuration
```

## Verification

Test boot was completed successfully:
- ✅ VM boots in ~2 seconds
- ✅ Host can ping VM (10.0.0.2)
- ✅ SSH connection works
- ✅ Basic commands work

See [test-boot.md](test-boot.md) for full details.

## Next Steps

Phase 2 will create the vmdev CLI framework for easier VM management.
