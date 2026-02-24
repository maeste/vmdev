---
id: VMDEV-19
title: Unit Test Coverage
status: Done
assignee: []
created_date: '2026-02-20 21:58'
updated_date: '2026-02-21 09:30'
labels:
  - testing
  - quality
milestone: m-3
dependencies:
  - VMDEV-6
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Achieve >70% test coverage across all packages.

**Packages to test:**
- pkg/types/
- internal/config/
- internal/template/
- internal/vm/
- internal/util/

**Implementation Notes:**
- Use table-driven tests for multiple scenarios
- Mock external dependencies (nix commands, filesystem)
- Use testify for assertions
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pkg/types/ coverage >80%
- [ ] #2 internal/config/ coverage >70%
- [ ] #3 internal/template/ coverage >70%
- [ ] #4 internal/vm/ coverage >70%
- [ ] #5 internal/util/ coverage >70%
- [ ] #6 go test -cover ./... shows overall >70%
- [ ] #7 All edge cases covered (errors, empty states)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Coverage report generated
- [ ] #2 CI fails if coverage drops below 70%
- [ ] #3 make build compiles successfully
- [ ] #4 go test ./... passes
- [ ] #5 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
