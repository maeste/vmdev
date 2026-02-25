---
id: FC-9
title: Implement VM start command
status: To Do
assignee: []
created_date: '2026-02-24 21:10'
updated_date: '2026-02-24 21:54'
labels: []
milestone: m-2
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Implement Firecracker client
Create pkg/firecracker/client.go with functions to:
- Start Firecracker process
- Configure VM via API
- Wait for ready state

### Step 2: Implement start command
In cmd/start.go:
- Read VM config from ~/vmdev/vms/{name}/config.json
- Check if VM already running (lock file)
- Ensure networking is up
- Start Firecracker with proper args
- Configure kernel, rootfs, network, machine
- Start microvm
- Wait for SSH port to be available

### Step 3: Store process info
- Save PID to ~/vmdev/vms/{name}/pid
- Save socket path

### Step 4: Document the command
- Add command help text
- Document usage in ~/vmdev/docs/usage/start.md

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `vmdev start myvm` boots VM in < 1 second
- [ ] #2 SSH accessible on assigned port
- [ ] #3 VM has network connectivity
- [ ] #4 `vmdev start` fails if VM already running
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->
<!-- AC:END -->
