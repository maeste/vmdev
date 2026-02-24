---
id: VMDEV-13
title: VM Rebuild Command
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 08:36'
labels:
  - vm
  - command
  - maintenance
milestone: m-2
dependencies:
  - VMDEV-6.3
  - VMDEV-6.1
priority: low
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev rebuild <name>` to rebuild a VM from scratch while preserving user data.

**Command:** `vmdev rebuild <name>`

**Implementation Notes:**
- Stop VM if running
- Back up VM config
- Remove old build artifacts
- Regenerate flake.nix and configuration.nix
- Run nix build
- Preserve shared folder (~/projects) data
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 VM stopped before rebuild
- [ ] #2 VM config backed up to ~/.vmdev/vms/<name>/config.yaml.bak
- [ ] #3 Old nix build artifacts removed
- [ ] #4 flake.nix and configuration.nix regenerated
- [ ] #5 nix build executed successfully
- [ ] #6 Shared folder (~/projects) data preserved
- [ ] #7 VM can be started after rebuild
- [ ] #8 Returns exit code 0 on success, 1 on error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for backup logic
- [ ] #2 Unit test for regeneration
- [ ] #3 Manual test with real VM
- [x] #4 make build compiles successfully
- [x] #5 go test ./... passes
<!-- DOD:END -->
