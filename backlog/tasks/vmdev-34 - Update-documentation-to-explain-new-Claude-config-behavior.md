---
id: VMDEV-34
title: Update documentation to explain new Claude config behavior
status: Done
assignee: []
created_date: '2026-02-21 14:08'
updated_date: '2026-02-21 14:19'
labels:
  - vmdev
  - docs
dependencies: []
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Update CLI help text and documentation to clearly explain the new default behavior for Claude config: copy-based (isolated) by default with --claude-mount as opt-in for direct mount. Users should understand that by default their VM gets its own copy that is isolated from the host and other VMs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Update vm create --help to explain copy-based behavior clearly
- [ ] #2 Document that default is copy (isolated)
- [ ] #3 Explain --claude-mount for direct mount
- [ ] #4 Document the ephemeral nature of default behavior
- [ ] #5 Update README with workflow explanation
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
## Implementation Plan for VMDEV-34

### Overview
Update CLI help text and documentation to explain the new default behavior.

### Key Changes Required

1. **cmd/vm.go** - Update create command help text:
   - Update Long description to explain copy-based behavior by default
   - Add examples for --claude-mount flag
   - Explain ephemeral nature of default behavior

2. **README.md** - Update if exists:
   - Document the new workflow for Claude config

### Files to Modify
- `cmd/vm.go` - Update help text

### Dependencies
- VMDEV-31 must be complete first (done)
<!-- SECTION:NOTES:END -->
