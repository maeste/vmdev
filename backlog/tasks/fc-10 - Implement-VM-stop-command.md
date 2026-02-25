---
id: FC-10
title: Implement VM stop command
status: Done
assignee: []
created_date: '2026-02-24 21:10'
updated_date: '2026-02-25 17:07'
labels: []
milestone: m-2
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Implement graceful shutdown
In cmd/stop.go:
- SSH into VM: `ssh -p {port} vmdev@localhost`
- Run: `sudo shutdown -h now` or use FIFO signal
- Wait for process to exit (timeout 30s)

### Step 2: Implement force kill fallback
- If graceful fails after timeout:
- Read PID from ~/vmdev/vms/{name}/pid
- Kill Firecracker process
- Log warning about force kill

### Step 3: Cleanup
- Remove socket file
- Update last_stopped in config.json

### Step 4: Document the command
- Add command help text
- Document usage in ~/vmdev/docs/usage/stop.md

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `vmdev stop myvm` triggers graceful shutdown
- [x] #2 VM SSH session ends cleanly
- [x] #3 Firecracker process terminates
- [x] #4 Timeout (30s) triggers force kill with warning
<!-- SECTION:DESCRIPTION:END -->
<!-- AC:END -->
