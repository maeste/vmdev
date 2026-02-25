# Ubuntu Rootfs Setup

## Overview
Minimal Ubuntu rootfs for Firecracker VMs, created with debootstrap.

## Details
- **Ubuntu Version**: Noble (24.04)
- **Variant**: minbase (minimal)
- **Created**: 2026-02-25
- **Compression**: squashfs

## Packages Installed
- openssh-server
- (base minimal system from debootstrap minbase)

## User Configuration
- **Username**: vmdev
- **Password**: vmdev
- **Groups**: sudo

## SSH Configuration
- PermitRootLogin: yes
- PasswordAuthentication: yes

## Image Size
- Compressed: 86MB
- Uncompressed: ~225MB

## Usage
This rootfs is used as the base image for Firecracker VMs. The VM will:
1. Boot with this squashfs as the root filesystem
2. Have SSH access via the configured network (tap/NAT)
3. User can SSH in with vmdev/vmdev credentials
