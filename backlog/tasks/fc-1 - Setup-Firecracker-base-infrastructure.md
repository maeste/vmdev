---
id: FC-1
title: Setup Firecracker base infrastructure
status: Done
assignee: []
created_date: '2026-02-24 21:09'
updated_date: '2026-02-25 14:48'
labels: []
milestone: m-0
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

This is a parent task that coordinates the completion of all Phase 1 subtasks. It completes when all base infrastructure is ready.

### Step 1: Verify all subtasks complete
- FC-2: Firecracker binary installed
- FC-3: Kernel downloaded
- FC-4: Rootfs prepared
- FC-5: Networking configured
- FC-6: Manual boot verified

### Step 2: Create setup overview documentation
Create ~/vmdev/docs/setup/README.md with:
- Overview of the setup process
- Links to each component's documentation
- Prerequisites checklist

### Step 3: Verify directory structure
Ensure all directories exist:
- ~/vmdev/assets/kernel/
- ~/vmdev/assets/rootfs/
- ~/vmdev/scripts/
- ~/vmdev/docs/setup/

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 #1 All Phase 1 subtasks complete
- [x] #2 #2 Firecracker can boot a VM
- [x] #3 #3 VM has network connectivity
- [x] #4 #4 Setup documentation complete at ~/vmdev/docs/setup/README.md
<!-- SECTION:DESCRIPTION:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
## Implementation Plan

### Step 1: Install Firecracker binary
- Download firecracker-v1.x.x-x86_64.tgz from GitHub releases
- Extract and install to /usr/local/bin or ~/bin
- Verify installation with `firecracker --version`

### Step 2: Download kernel
- Download vmlinux from Firecracker releases (firecracker-{version}-vmlinux)
- Place in ~/vmdev/assets/kernel/
- Verify file exists and is valid

### Step 3: Prepare rootfs
- Download Ubuntu minimal rootfs or create one using debootstrap
- Configure basic user with SSH access
- Place in ~/vmdev/assets/rootfs/
- Verify rootfs boots

### Step 4: Setup networking
- Create tap0 device
- Configure IP forwarding (sysctl)
- Setup NAT/iptables rules
- Verify host can ping VM and vice versa

### Step 5: Test boot
- Run firecracker with minimal config
- Verify VM boots to login prompt
- Test SSH connectivity
<!-- SECTION:PLAN:END -->

<!-- AC:END -->
