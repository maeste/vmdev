---
id: VMDEV-24
title: CI/CD Pipeline
status: To Do
assignee: []
created_date: '2026-02-20 21:58'
updated_date: '2026-02-21 08:58'
labels:
  - ci
  - github-actions
  - release
milestone: m-3
dependencies:
  - VMDEV-19
  - VMDEV-20
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Set up GitHub Actions for build, test, lint, and release.

**Workflows:**
- ci.yml: Build and test on push/PR
- lint.yml: golangci-lint
- release.yml: Build binaries and create release
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ci.yml: go build, go test on every push
- [ ] #2 ci.yml: runs on main and PRs
- [ ] #3 lint.yml: golangci-lint with standard config
- [ ] #4 release.yml: triggered on version tags
- [ ] #5 release.yml: builds for linux/amd64
- [ ] #6 release.yml: creates GitHub release with binary
- [ ] #7 release.yml: generates release notes from commits
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 CI passes on main branch
- [ ] #2 Release workflow tested with dry-run
- [ ] #3 make build compiles successfully
- [ ] #4 go test ./... passes
- [ ] #5 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
