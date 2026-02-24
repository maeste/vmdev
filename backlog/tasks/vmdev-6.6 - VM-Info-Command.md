---
id: VMDEV-6.6
title: VM Info Command
status: Done
assignee: []
created_date: '2026-02-20 21:56'
updated_date: '2026-02-21 01:10'
labels:
  - vm
  - command
  - info
milestone: m-0
dependencies: []
parent_task_id: VMDEV-6
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev info <name>` command to display detailed VM information.

**Command:** `vmdev info <name> [--export]`

**Implementation Notes:**
- Load VM config from disk
- Display formatted information
- Support export to YAML for sharing
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 VM config loaded and displayed
- [ ] #2 Information shown: name, status, resources, runtimes, AI provider, SSH port, created date
- [ ] #3 If running: show resource usage (optional)
- [ ] #4 SSH connection command shown
- [ ] #5 --export flag outputs YAML config to stdout
- [ ] #6 Returns exit code 0 on success, 1 on error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for config loading
- [ ] #2 Unit test for YAML export format
<!-- DOD:END -->
