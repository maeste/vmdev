---
id: VMDEV-10
title: Improved Error Messages
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 08:21'
labels:
  - ux
  - errors
  - quality
milestone: m-1
dependencies:
  - VMDEV-6
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Enhance error messages with context and actionable suggestions.

**Implementation Notes:**
- Wrap all errors with context using fmt.Errorf("context: %w", err)
- Add suggestion strings for common errors
- Include relevant file paths in errors
- Use consistent error format
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 All errors wrapped with context (what operation failed)
- [ ] #2 Common errors include suggested fixes
- [ ] #3 File paths included where relevant
- [ ] #4 Consistent error format: Operation failed: reason. Suggestion: fix
- [ ] #5 Errors color-coded (red) in output
- [ ] #6 Exit code 1 on all errors
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Audit of all error paths
- [x] #2 Documentation of error codes/messages
<!-- DOD:END -->
