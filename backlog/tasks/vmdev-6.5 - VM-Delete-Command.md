---
id: VMDEV-6.5
title: VM Delete Command
status: Done
assignee: []
created_date: '2026-02-20 21:56'
updated_date: '2026-02-21 01:11'
labels:
  - vm
  - command
  - delete
milestone: m-0
dependencies:
  - VMDEV-6.3
parent_task_id: VMDEV-6
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev delete <name>` command to remove a VM and its files.

**Command:** `vmdev delete <name> [--force]`

**Implementation Notes:**
- Require --force flag for safety
- Stop VM if running
- Remove VM directory
- Clean up nix store references (optional)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 --force flag required for deletion (safety)
- [ ] #2 VM stopped automatically if running
- [ ] #3 VM directory ~/.vmdev/vms/<name> completely removed
- [ ] #4 User confirmation shown before deletion
- [ ] #5 Error if VM doesn't exist
- [ ] #6 Returns exit code 0 on success, 1 on error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for force flag requirement
- [ ] #2 Unit test for running VM handling
- [ ] #3 Unit test for directory removal
<!-- DOD:END -->
