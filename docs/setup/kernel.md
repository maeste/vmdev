# Firecracker Kernel Setup

## Overview
Downloaded Firecracker-compatible Linux kernel from the official CI builds.

## Details
- **Source**: Firecracker CI builds (s3.amazonaws.com/spec.ccfc.min)
- **Version**: 6.1.155
- **Architecture**: x86_64
- **File**: /home/maeste/project/vmdev/assets/kernel/vmlinux
- **Size**: 42.2MB
- **Format**: ELF 64-bit LSB executable, statically linked

## Download URL
```
https://s3.amazonaws.com/spec.ccfc.min/firecracker-ci/20260107-89702a77e4c2-0/x86_64/vmlinux-6.1.155
```

## Verification
```bash
file /home/maeste/project/vmdev/assets/kernel/vmlinux
# Output: ELF 64-bit LSB executable, x86-64, version 1 (SYSV), statically linked
```

## Usage
This kernel is used as the boot kernel for Firecracker VMs. The kernel is configured for:
- Serial console (ttyS0)
- Network via virtio (configured at runtime)
- Squashfs root filesystem support
