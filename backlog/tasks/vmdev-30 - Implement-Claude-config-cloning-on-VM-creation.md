---
id: VMDEV-30
title: Implement Claude config cloning on VM creation
status: Done
assignee: []
created_date: '2026-02-21 13:12'
updated_date: '2026-02-21 13:58'
labels:
  - vmdev
  - feature
  - integration
dependencies:
  - VMDEV-26
  - VMDEV-27
  - VMDEV-28
  - VMDEV-29
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement the logic to clone Claude config directories during VM creation based on template or explicit path
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 VM creation with --claude-template default copies config and adds share
- [x] #2 VM creation with --claude-config /path works correctly
- [x] #3 Default behavior (no flag) uses ~/.claude/ as template source
- [x] #4 Created VM has correct claude config mounted at /home/dev/.claude/
- [x] #5 Two VMs with different templates have different configs accessible
<!-- AC:END -->
