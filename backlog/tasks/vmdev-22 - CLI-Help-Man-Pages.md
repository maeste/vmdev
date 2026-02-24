---
id: VMDEV-22
title: CLI Help & Man Pages
status: Done
assignee: []
created_date: '2026-02-20 21:58'
updated_date: '2026-02-21 09:30'
labels:
  - documentation
  - cli
  - help
milestone: m-3
dependencies:
  - VMDEV-4
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Comprehensive CLI help and man page generation.

**Implementation Notes:**
- Add detailed help text to all commands
- Add examples to command help
- Generate man pages using cobra
- Support shell completion generation
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 All commands have detailed help text
- [ ] #2 Each command has 1-2 examples in help
- [ ] #3 Man pages generated in docs/man/
- [ ] #4 Shell completion for bash, zsh, fish
- [ ] #5 vmdev completion <shell> command works
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Help text reviewed for clarity
- [ ] #2 Man pages installable
- [ ] #3 make build compiles successfully
- [ ] #4 go test ./... passes
- [ ] #5 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
