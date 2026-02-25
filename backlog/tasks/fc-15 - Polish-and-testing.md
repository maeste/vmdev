---
id: FC-15
title: Polish and testing
status: To Do
assignee: []
created_date: '2026-02-24 21:11'
updated_date: '2026-02-24 21:55'
labels: []
milestone: m-5
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Improve error handling
- Add descriptive error messages for all failure cases
- Handle: VM not found, already running, not running, template not found
- Use proper exit codes (1 for error, 0 for success)

### Step 2: CLI polish
- Add bash/zsh completions via Cobra
- Add `--verbose` flag for debug output
- Add `--quiet` flag for minimal output
- Consistent formatting across all commands

### Step 3: Create main documentation
- Create ~/vmdev/README.md with:
  - Installation instructions
  - Quick start guide
  - Command reference
  - Examples for common workflows

### Step 4: End-to-end testing
- Test all commands in sequence
- Test error cases
- Test networking edge cases

### Step 5: Document the project
- Final documentation review
- Ensure all docs are in ~/vmdev/docs/

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 All commands have consistent help text
- [ ] #2 Error messages are helpful and actionable
- [ ] #3 Bash completions work for vmdev commands
- [ ] #4 README.md documents all workflows
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->
<!-- AC:END -->
