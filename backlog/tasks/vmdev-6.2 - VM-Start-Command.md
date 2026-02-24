---
id: VMDEV-6.2
title: VM Start Command
status: Done
assignee: []
created_date: '2026-02-20 21:56'
updated_date: '2026-02-21 01:11'
labels:
  - vm
  - command
  - start
milestone: m-0
dependencies:
  - VMDEV-6.1
references:
  - vmdev-spec/templates/zellij-layouts/three-pane.kdl
  - vmdev-spec/templates/zellij-layouts/config.kdl
parent_task_id: VMDEV-6
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev start <name>` command to start a VM and connect via SSH with Zellij.

This command starts the microvm and establishes an SSH connection with Zellij session.

**Command:** `vmdev start <name>`

**Implementation Notes:**
- Verify VM exists and is built
- Run `nix run` to start microvm in background
- Poll for SSH availability (port forwarding)
- Connect via SSH with Zellij session
- Auto-start Zellij with 3-pane layout from template
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 VM existence verified before starting
- [ ] #2 nix run command executed to start microvm
- [ ] #3 SSH availability checked with timeout (30 seconds default)
- [ ] #4 Zellij session created with VM name
- [ ] #5 SSH connection established inside Zellij
- [ ] #6 3-pane layout loaded from zellij template
- [ ] #7 VMDEV_NO_ZELLIJ env var bypasses Zellij (direct SSH)
- [ ] #8 Returns exit code 0 on success, 1 on error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for VM existence check
- [ ] #2 Unit test for SSH availability polling
- [ ] #3 Unit test for Zellij session creation (mocked)
- [ ] #4 Manual test with real VM
<!-- DOD:END -->
