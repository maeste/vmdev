---
id: VMDEV-9
title: Progress Indicators
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 07:58'
labels:
  - ux
  - progress
  - feedback
milestone: m-1
dependencies:
  - VMDEV-6.1
  - VMDEV-6.2
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Add progress bars and spinners for long-running operations.

Long operations: nix build, nix run, VM startup

**Implementation Notes:**
- Use progress bar for determinate operations (nix build)
- Use spinner for indeterminate operations (VM startup wait)
- Clear status messages on completion
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Progress bar for nix build (estimates based on template complexity)
- [ ] #2 Spinner for nix run startup
- [ ] #3 Spinner for SSH availability polling
- [ ] #4 Progress cleared on completion
- [ ] #5 Progress works in all terminals (check TTY)
- [ ] #6 Quiet mode (--quiet) disables progress output
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Unit tests for progress bar
- [x] #2 Unit tests for spinner
- [x] #3 Manual test in various terminals
<!-- DOD:END -->
