---
id: VMDEV-27
title: Implement Claude config templates system
status: Done
assignee: []
created_date: '2026-02-21 13:11'
updated_date: '2026-02-21 13:48'
labels:
  - vmdev
  - feature
  - templates
dependencies:
  - VMDEV-26
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Create a template system for Claude config presets that users can clone from when creating VMs
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ClaudeConfigTemplate struct defined with Name, Description, SourcePath fields
- [x] #2 At least 3 default templates implemented (default, minimal, coding)
- [x] #3 Template discovery/loading logic implemented
- [x] #4 vmdev claude-templates list command shows available templates
- [x] #5 vmdev claude-templates show <name> displays template details
<!-- AC:END -->
