---
id: VMDEV-20
title: Integration Tests
status: Done
assignee: []
created_date: '2026-02-20 21:58'
updated_date: '2026-02-21 13:07'
labels:
  - testing
  - integration
  - quality
milestone: m-3
dependencies:
  - VMDEV-6
  - VMDEV-19
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Create integration tests for full VM lifecycle with mocked nix.

**Test Scenarios:**
- Full create → start → stop → delete cycle
- Template composition
- Error handling
- Concurrent operations
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tests/integration/ directory created
- [ ] #2 Test: create VM with various configurations
- [ ] #3 Test: start/stop cycle
- [ ] #4 Test: error scenarios (missing VM, already running)
- [ ] #5 Test: template composition correctness
- [ ] #6 Mock nix commands for CI
- [ ] #7 Integration tests run in CI (optional, may require nix)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Integration test suite documented
- [ ] #2 CI workflow runs integration tests
- [ ] #3 make build compiles successfully
- [ ] #4 go test ./... passes
- [ ] #5 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
