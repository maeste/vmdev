---
id: VMDEV-14
title: VM Update Command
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
  - VMDEV-6.2
priority: low
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev update <name>` to update packages in a VM without rebuilding.

**Command:** `vmdev update <name>`

**Implementation Notes:**
- Run nix flake update in VM directory
- Apply system updates via nixos-rebuild switch (if supported)
- Update nixpkgs to latest
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 nix flake update executed in VM directory
- [ ] #2 System packages updated (if VM is running)
- [ ] #3 Rollback option available if update fails
- [ ] #4 Update status displayed
- [ ] #5 Returns exit code 0 on success, 1 on error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for flake update
- [ ] #2 Unit test for error handling
- [x] #3 make build compiles successfully
- [x] #4 go test ./... passes
<!-- DOD:END -->
