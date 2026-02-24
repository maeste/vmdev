---
id: VMDEV-11
title: Template List Command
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
Implement `vmdev template list` to show available templates.

**Command:** `vmdev template list [--type <category>]`

**Implementation Notes:**
- Use template.Discover() to get templates
- Group by category (base, runtimes, ai-providers, zellij-layouts)
- Show template name and description
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Templates listed grouped by category
- [ ] #2 Each template shows: name, description
- [ ] #3 --type flag filters to specific category
- [ ] #4 Output formatted as table
- [ ] #5 Returns exit code 0
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Unit test for template listing
- [x] #2 Unit test for type filtering
<!-- DOD:END -->
