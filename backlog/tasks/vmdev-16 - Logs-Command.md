---
id: VMDEV-16
title: Logs Command
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 13:20'
labels:
  - diagnostics
  - command
milestone: m-2
dependencies:
  - VMDEV-6.2
priority: low
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev logs <name>` to view VM logs.

**Command:** `vmdev logs <name> [-f] [--lines N]`

**Implementation Notes:**
- Read logs from ~/.vmdev/vms/<name>/logs/
- Support -f for follow mode (tail -f)
- Support --lines for line limit
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Boot logs displayed
- [ ] #2 System logs displayed (journal)
- [ ] #3 -f flag enables follow mode (live updates)
- [ ] #4 --lines N limits output to last N lines
- [ ] #5 Colorized log output (errors in red)
- [ ] #6 Returns exit code 0
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for log reading
- [ ] #2 Unit test for follow mode
- [ ] #3 make build compiles successfully
- [ ] #4 go test ./... passes
- [ ] #5 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
