---
id: VMDEV-29
title: Add CLI commands for Claude config
status: Done
assignee: []
created_date: '2026-02-21 13:12'
updated_date: '2026-02-21 13:54'
labels:
  - vmdev
  - feature
  - cli
dependencies:
  - VMDEV-26
  - VMDEV-27
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Add CLI commands and flags for creating VMs with Claude config templates or custom configs
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 vm create command accepts --claude-template flag
- [x] #2 vm create command accepts --claude-config flag
- [x] #3 claude-templates list command works
- [x] #4 claude-templates show command works
- [x] #5 Help text documents new flags properly
<!-- AC:END -->
