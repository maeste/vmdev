---
id: VMDEV-6.4
title: VM List Command
status: Done
assignee: []
created_date: '2026-02-20 21:56'
updated_date: '2026-02-21 01:10'
labels:
  - vm
  - command
  - list
milestone: m-0
dependencies: []
parent_task_id: VMDEV-6
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev list` command to display all VMs with their status.

**Command:** `vmdev list [--running] [--json]`

**Implementation Notes:**
- Scan ~/.vmdev/vms/ directory for VM configs
- Determine running status (process check or port check)
- Format output as table or JSON
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 All VMs from ~/.vmdev/vms/ listed
- [ ] #2 Columns shown: NAME, STATUS, RUNTIME, AI, CREATED
- [ ] #3 STATUS values: running, stopped, building
- [ ] #4 --running flag filters to only running VMs
- [ ] #5 --json flag outputs JSON array format
- [ ] #6 Empty state handled with helpful message
- [ ] #7 Returns exit code 0 always
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for directory scanning
- [ ] #2 Unit test for status determination
- [ ] #3 Unit test for JSON output format
- [ ] #4 Unit test for empty directory handling
<!-- DOD:END -->
