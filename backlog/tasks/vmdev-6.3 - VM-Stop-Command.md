---
id: VMDEV-6.3
title: VM Stop Command
status: Done
assignee: []
created_date: '2026-02-20 21:56'
updated_date: '2026-02-21 01:11'
labels:
  - vm
  - command
  - stop
milestone: m-0
dependencies:
  - VMDEV-6.2
parent_task_id: VMDEV-6
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev stop <name>` command to gracefully stop a running VM.

**Command:** `vmdev stop <name>`

**Implementation Notes:**
- Check if VM is running
- Send shutdown signal via SSH or QEMU monitor
- Wait for clean shutdown with timeout
- Handle unresponsive VMs
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 VM running status checked before stop attempt
- [ ] #2 Graceful shutdown signal sent (SSH: sudo shutdown or QEMU monitor)
- [ ] #3 Shutdown completion verified with timeout (30 seconds)
- [ ] #4 Force kill option for unresponsive VMs (--force flag)
- [ ] #5 Status message displayed during shutdown
- [ ] #6 Returns exit code 0 on success, 1 on error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for running status check
- [ ] #2 Unit test for shutdown signal sending (mocked)
- [ ] #3 Unit test for timeout handling
<!-- DOD:END -->
