---
id: FC-2
title: Install Firecracker binary
status: Done
assignee: []
created_date: '2026-02-24 21:09'
updated_date: '2026-02-25 09:07'
labels: []
milestone: m-0
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Check current environment
- Check if Firecracker is already installed: `which firecracker`
- Check version if installed: `firecracker --version`

### Step 2: Download Firecracker
- Run: `curl -L https://github.com/firecracker-microvm/firecracker/releases/download/v1.8.0/firecracker-v1.8.0-x86_64.tgz -o /tmp/firecracker.tgz`

### Step 3: Extract
- Run: `tar -xzf /tmp/firecracker.tgz -C /tmp/`
- Verify: `ls /tmp/firecracker-v1.8.0-x86_64/`

### Step 4: Install
- Copy firecracker binary to ~/bin or /usr/local/bin
- Make executable: `chmod +x`
- Verify: `firecracker --version`

### Step 5: Document installation
- Create ~/vmdev/docs/setup/firecracker.md with:
  - Download URL used
  - Installation path
  - Version verified
  - Any issues encountered

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `firecracker --version` returns v1.8.0 or later
- [ ] #2 Binary is executable by current user
- [ ] #3 No sudo required for basic operations
<!-- SECTION:DESCRIPTION:END -->
<!-- AC:END -->
