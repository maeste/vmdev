---
id: VMDEV-6.7
title: VM SSH Command
status: Done
assignee: []
created_date: '2026-02-20 21:56'
updated_date: '2026-02-21 01:11'
labels:
  - vm
  - command
  - ssh
milestone: m-0
dependencies:
  - VMDEV-6.2
parent_task_id: VMDEV-6
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev ssh <name>` command for direct SSH access without Zellij.

**Command:** `vmdev ssh <name>`

**Implementation Notes:**
- Connect to running VM via SSH
- Use configured SSH port
- Pass through signals correctly
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 VM must be running (error if not)
- [ ] #2 SSH connection established to correct port
- [ ] #3 Interactive terminal session works
- [ ] #4 Signals (Ctrl+C, Ctrl+D) passed through correctly
- [ ] #5 Returns exit code from SSH session
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for running check
- [ ] #2 Unit test for SSH command construction
<!-- DOD:END -->
