---
id: VMDEV-6
title: VM Management - Core Commands
status: Done
assignee: []
created_date: '2026-02-20 21:50'
updated_date: '2026-02-21 01:11'
labels:
  - vm
  - commands
  - core
milestone: m-0
dependencies:
  - VMDEV-4
  - VMDEV-5
references:
  - vmdev-spec/SPEC.md
  - vmdev-spec/docs/WORKFLOWS.md
  - vmdev-spec/examples/
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement all core VM lifecycle commands: create, start, stop, delete, list, info, ssh.

This is the main functionality of vmdev - managing the complete lifecycle of NixOS microVMs.

**References:**
- vmdev-spec/SPEC.md - CLI Commands section
- vmdev-spec/docs/WORKFLOWS.md - Usage examples
- vmdev-spec/examples/ - Generated file examples
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 All 7 core commands implemented: create, start, stop, delete, list, info, ssh
- [ ] #2 Each command has proper flag parsing and validation
- [ ] #3 Colored output for user feedback (blue=info, green=success, red=error)
- [ ] #4 VM state tracked in ~/.vmdev/vms/<name>/ directory
- [ ] #5 Error messages are helpful and actionable
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Each command has unit tests in cmd/*_test.go
- [ ] #2 Integration tests with mock nix commands
- [ ] #3 All commands return correct exit codes (0 success, 1 error)
- [ ] #4 go vet passes for all cmd files
<!-- DOD:END -->
