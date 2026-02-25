---
id: FC-16
title: FC-16 - Implement VM snapshot command
status: To Do
assignee: []
created_date: '2026-02-25 21:04'
labels: []
milestone: m-6
dependencies: []
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Add snapshot config to VMConfig
In pkg/config/vm.go:
- Add SnapshotPath field to VMConfig
- Add IsSnapshot boolean to track if VM was created from snapshot

### Step 2: Implement snapshot command
In cmd/snapshot.go:
- Take VM name as argument
- Check if VM is running (must be stopped to snapshot)
- Create snapshot directory: vms/{name}/snapshots/
- Use Firecracker API to create memory snapshot
- Copy rootfs to create disk snapshot
- Save snapshot metadata (timestamp, memory size, disk size)

### Step 3: Implement restore command
In cmd/restore.go:
- Take VM name and optional snapshot name as arguments
- Use Firecracker's --snapshot-config flag to enable snapshot resume
- Start Firecracker with snapshot files
- Skip kernel/initrd loading, use saved state

### Step 4: Modify start command
In cmd/start.go:
- Check if VM has snapshot available
- Add --force-fresh flag to override snapshot usage
- Auto-detect snapshot if available

### Step 5: Add snapshot list command
In cmd/snapshot/list.go:
- List available snapshots for a VM
- Show timestamp, memory size, disk size

## Acceptance Criteria
- [ ] #1 `vmdev snapshot myvm` creates snapshot files
- [ ] #2 `vmdev restore myvm` starts VM from snapshot
- [ ] #3 Snapshot restore starts in ~50ms
- [ ] #4 `vmdev snapshot list` shows available snapshots
<!-- SECTION:DESCRIPTION:END -->
