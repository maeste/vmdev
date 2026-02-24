---
id: VMDEV-31
title: Change default Claude config to copy-based (isolated) behavior
status: Done
assignee: []
created_date: '2026-02-21 14:05'
updated_date: '2026-02-21 14:15'
labels:
  - vmdev
  - feature
  - claude-config
dependencies: []
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Change that when creating a VM with -- the default behavior soclaude-template or --claude-config, the Claude config is COPIED into the VM's directory rather than directly mounted. This gives each VM an independent copy of the Claude config that is isolated from the host and other VMs. By default, changes in the VM are ephemeral (lost on rebuild/restart).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Change default behavior to COPY Claude config into VM directory at creation time
- [ ] #2 VM gets independent copy at ~/claude/ in VM's storage (not host's ~/.claude)
- [ ] #3 Changes in VM are ephemeral - lost on rebuild/restart by default
- [ ] #4 Full isolation between VMs - changes in one VM don't affect others
- [ ] #5 Generate new source path for each VM (e.g., ~/.vmdev/vms/<name>/claude/)
- [ ] #6 Ensure build still compiles and works
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
## Implementation Plan for VMDEV-31

### Overview
Change default behavior to COPY Claude config into VM directory at creation time, giving each VM an isolated copy.

### Key Changes Required

1. **types/types.go** - Add `Mode` field to `ClaudeShareConfig`:
   - Add `Mode string` field (values: "copy", "mount")
   - Default to "copy" for isolation

2. **cmd/vm.go** - Modify create command:
   - Default behavior: when `--claude-template` or `--claude-config` is specified, COPY the config to VM directory
   - Store source path in config for later persistence
   - Add logic to copy files instead of mounting directly

3. **internal/vm/vm.go** - Update GenerateConfig:
   - When Mode is "copy", use the VM-local path (not host path) for mounting
   - Add new field for local copy path

4. **Implementation steps**:
   - Step 1: Update types to support copy mode
   - Step 2: Modify create command to copy config files
   - Step 3: Update nix config generation for copy mode (use local path)
   - Step 4: Test build

### Files to Modify
- `pkg/types/types.go` - Add Mode field
- `cmd/vm.go` - Copy logic in runCreate
- `internal/vm/vm.go` - GenerateConfig for copy mode

### Dependencies
- None (this is foundational)
<!-- SECTION:NOTES:END -->
