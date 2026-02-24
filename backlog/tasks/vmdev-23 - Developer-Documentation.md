---
id: VMDEV-23
title: Developer Documentation
status: Done
assignee: []
created_date: '2026-02-20 21:58'
updated_date: '2026-02-21 09:30'
labels:
  - documentation
  - contributing
milestone: m-3
dependencies: []
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Create documentation for contributors and developers.

**Documents:**
- docs/CONTRIBUTING.md - How to contribute
- docs/ARCHITECTURE.md - System architecture
- docs/TEMPLATES.md - Template development guide
- docs/SECURITY.md - Security model and practices
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 CONTRIBUTING.md with: setup, testing, PR process, code style
- [ ] #2 ARCHITECTURE.md with: package overview, data flow, design decisions
- [ ] #3 TEMPLATES.md with: template structure, creating new templates, best practices
- [ ] #4 SECURITY.md with: security model, secrets handling, reporting
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 All docs reviewed for accuracy
- [ ] #2 Code examples in docs are tested
- [ ] #3 make build compiles successfully
- [ ] #4 go test ./... passes
- [ ] #5 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
