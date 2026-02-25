---
id: FC-3
title: Download Firecracker-compatible kernel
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

### Step 1: Check for existing kernel
- Check if vmlinux exists in common locations
- Check ~/vmdev/assets/kernel/

### Step 2: Download kernel
- Download vmlinux from Firecracker releases matching the Firecracker version
- URL: https://github.com/firecracker-microvm/firecracker/releases/download/v1.8.0/vmlinux
- Place in ~/vmdev/assets/kernel/

### Step 3: Verify kernel
- Check file exists and is valid ELF executable
- Verify it's the correct architecture: `file vmlinux`

### Step 4: Document installation
- Create ~/vmdev/docs/setup/kernel.md with:
  - Download URL used
  - File location
  - Kernel version (uname -a from extracted)
  - SHA256 checksum if available

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 vmlinux file exists in ~/vmdev/assets/kernel/
- [x] #2 File is valid Linux kernel (ELF 64-bit)
- [x] #3 Kernel version is compatible with Firecracker v1.8.0
<!-- SECTION:DESCRIPTION:END -->
<!-- AC:END -->
