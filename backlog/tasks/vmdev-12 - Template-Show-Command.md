---
id: VMDEV-12
title: Template Show Command
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 08:21'
labels:
  - template
  - command
milestone: m-1
dependencies:
  - VMDEV-5
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev template show <name>` to display template details.

**Command:** `vmdev template show <name>`

**Implementation Notes:**
- Load template content
- Display template metadata
- Show template file content with syntax highlighting (optional)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Template content displayed
- [ ] #2 Metadata shown: type, description, requirements
- [ ] #3 Error if template doesn't exist
- [ ] #4 Returns exit code 0 on success, 1 on error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Unit test for template display
- [x] #2 Unit test for missing template handling
<!-- DOD:END -->
