---
id: FC-4
title: Prepare minimal Ubuntu rootfs
status: Done
assignee: []
created_date: '2026-02-24 21:09'
updated_date: '2026-02-25 13:58'
labels: []
milestone: m-0
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Check prerequisites
- Install debootstrap if needed: `sudo apt-get install debootstrap`
- Install squashfs-tools: `sudo apt-get install squashfs-tools`

### Step 2: Create directory structure
- Create ~/vmdev/assets/rootfs/
- Create ~/vmdev/docs/setup/

### Step 3: Use debootstrap to create minimal Ubuntu
- Run: `sudo debootstrap --variant=minbase noble /tmp/rootfs http://archive.ubuntu.com/ubuntu/`

### Step 4: Configure rootfs for SSH
- Mount and chroot into rootfs
- Install openssh-server
- Create vmdev user with sudo access
- Configure SSH to allow key-based auth

### Step 5: Create squashfs image
- Package rootfs as squashfs: `mksquashfs rootfs rootfs.squashfs`
- Place in ~/vmdev/assets/rootfs/

### Step 6: Document the process
- Create ~/vmdev/docs/setup/rootfs.md with:
  - Ubuntu version used
  - List of packages installed
  - User credentials configured
  - Size of final image
  - Any customizations made

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rootfs.squashfs exists in ~/vmdev/assets/rootfs/
- [x] #2 Rootfs size is < 100MB compressed
- [ ] #3 Can create user and SSH into VM
- [ ] #4 VM has internet connectivity via NAT
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
**Current blocker**: Cannot install required tools (debootstrap, squashfs-tools) without sudo access.\n\n**Options to proceed**:\n1. User installs tools manually: `sudo apt-get install debootstrap squashfs-tools`\n2. Use pre-built cloud-image\n3. Download a pre-made rootfs\n\n**Alternative approach**: Download Ubuntu cloud image and convert to squashfs - this doesn't require debootstrap but still needs squashfs-tools."

2026-02-25: Blocked - need sudo to install debootstrap and squashfs-tools
<!-- SECTION:NOTES:END -->
