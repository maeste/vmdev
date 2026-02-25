---
id: FC-6
title: Verify manual VM boot works
status: Done
assignee: []
created_date: '2026-02-24 21:09'
updated_date: '2026-02-25 14:46'
labels: []
milestone: m-0
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Create Firecracker config
Create ~/vmdev/test-vm/ directory with config.json:
```json
{
  "boot-source": {
    "kernel_image_path": "/home/user/vmdev/assets/kernel/vmlinux",
    "boot_args": "console=ttyS0 reboot=k panic=1 ip=10.0.0.2::10.0.0.1:255.255.255.0::eth0:off"
  },
  "root-drive": {
    "drive_id": "rootfs",
    "path_on_host": "/home/user/vmdev/assets/rootfs/rootfs.squashfs",
    "is_read_only": true
  },
  "network-interfaces": [
    {
      "iface_id": "eth0",
      "guest_ip": "10.0.0.2",
      "host_ip": "10.0.0.1",
      "tap_name": "tap0"
    }
  ],
  "machine-config": {
    "vcpu_count": 1,
    "mem_size_mib": 512
  }
}
```

### Step 2: Start Firecracker
- Run firecracker with socket: `firecracker --api-socket /tmp/fc.sock`
- Configure via HTTP API (curl or fcctl)
- Start microvm

### Step 3: Wait for boot
- Wait 5-10 seconds for VM to boot

### Step 4: Verify connectivity
- Test SSH: `ssh -o StrictHostKeyChecking=no -o ConnectTimeout=5 vmdev@10.0.0.2`
- Run basic commands: `uname -a`, `ping -c 1 8.8.8.8`

### Step 5: Document results
- Create ~/vmdev/docs/setup/test-boot.md with:
  - Full Firecracker config used
  - Boot time observed
  - Network test results
  - Any issues encountered

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 VM boots to login prompt within 5 seconds
- [x] #2 SSH connection succeeds from host
- [x] #3 VM has internet access (can ping 8.8.8.8)
- [x] #4 Basic commands work (ls, uname, ping)
<!-- SECTION:DESCRIPTION:END -->
<!-- AC:END -->
