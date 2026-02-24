---
id: VMDEV-4
title: CLI Framework
status: Done
assignee: []
created_date: '2026-02-20 21:50'
updated_date: '2026-02-21 00:52'
labels:
  - cli
  - cobra
  - foundation
milestone: m-0
dependencies:
  - VMDEV-1
references:
  - vmdev-spec/docs/QUICKSTART.md
  - vmdev-spec/SPEC.md
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Set up Cobra CLI framework with root command and command registration system.

This task creates the command structure that all other commands will plug into.

**References:**
- vmdev-spec/docs/QUICKSTART.md - CLI Commands section
- vmdev-spec/SPEC.md - CLI Commands reference
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Root command created with Use: 'vmdev' and Short description
- [ ] #2 Version flag (--version, -v) displays version information
- [ ] #3 Persistent flag for config path (--config)
- [ ] #4 Proper error handling with colored output using fatih/color
- [ ] #5 cmd.Execute() function exported for main.go
- [ ] #6 Placeholder registration for all core commands: create, start, stop, delete, list, info, ssh
- [ ] #7 Placeholder registration for template commands: list, show
- [ ] #8 Placeholder registration for diagnostic commands: doctor, logs
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 ./vmdev --help shows all command categories
- [ ] #2 ./vmdev --version outputs version string
- [ ] #3 ./vmdev returns exit code 0 for help, 1 for errors
- [ ] #4 go vet passes for cmd package
<!-- DOD:END -->
