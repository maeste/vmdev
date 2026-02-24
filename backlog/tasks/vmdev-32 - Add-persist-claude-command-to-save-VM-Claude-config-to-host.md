---
id: VMDEV-32
title: Add persist-claude command to save VM Claude config to host
status: Done
assignee: []
created_date: '2026-02-21 14:05'
updated_date: '2026-02-21 14:17'
labels:
  - vmdev
  - feature
  - cli
dependencies: []
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Add a new command 'vmdev vm persist-claude <name>' that allows users to explicitly save/persist their Claude config changes from within a VM back to the host. This enables the workflow where changes in the VM are ephemeral by default but can be explicitly saved when the user wants to keep them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Add 'vmdev vm persist-claude <name>' command
- [ ] #2 Command copies current VM's ~/claude/ back to host's source directory
- [ ] #3 Preserves the original source path used when VM was created
- [ ] #4 Shows confirmation message with what was persisted
- [ ] #5 Works with both copy-based VMs
- [ ] #6 Help text documents new command
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
## Implementation Plan for VMDEV-32

### Overview
Add a new 'vmdev vm persist-claude <name>' command to save ephemeral Claude config changes back to the host.

### Key Changes Required

1. **cmd/vm.go** - Add new persistClaudeCmd:
   - Add new cobra command "persist-claude" under vm command
   - Load VM config to check if it has Claude config with OriginalSource
   - Copy the VM's claude directory back to the original source path
   - Show confirmation message

2. **Implementation**:
   - Add command that takes VM name as argument
   - Check if VM has Claude config with Mode="copy" and OriginalSource set
   - Copy from VM's local claude directory back to original source
   - Show what was persisted

### Files to Modify
- `cmd/vm.go` - Add persistClaudeCmd

### Dependencies
- VMDEV-31 must be complete first (done)
<!-- SECTION:NOTES:END -->
