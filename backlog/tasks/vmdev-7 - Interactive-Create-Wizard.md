---
id: VMDEV-7
title: Interactive Create Wizard
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 07:58'
labels:
  - ux
  - wizard
  - interactive
milestone: m-1
dependencies:
  - VMDEV-6.1
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement interactive prompts for VM creation when no flags are provided.

This provides a user-friendly way to create VMs without memorizing flags.

**Command:** `vmdev create` (no name/flags)

**Implementation Notes:**
- Prompt for VM name with validation
- Multi-select for runtimes (checkbox style)
- Select AI provider from list
- Configure resources with sensible defaults
- Preview configuration before creation
- Allow abort with Ctrl+C
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 VM name prompt with validation (alphanumeric, dashes)
- [ ] #2 Runtime selection: multi-select from available runtimes
- [ ] #3 AI provider selection: single select from available providers
- [ ] #4 Resource configuration: vCPU and memory with defaults
- [ ] #5 Configuration preview before creation
- [ ] #6 Confirmation prompt before proceeding
- [ ] #7 Ctrl+C handling: clean exit without partial state
- [ ] #8 Works with terminal UI libraries (e.g., survey, promptui)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Unit tests for prompt logic
- [x] #2 Unit tests for validation
- [x] #3 Manual test of full wizard flow
<!-- DOD:END -->
