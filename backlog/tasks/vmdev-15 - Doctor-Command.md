---
id: VMDEV-15
title: Doctor Command
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 08:36'
labels:
  - diagnostics
  - command
  - quality
milestone: m-2
dependencies:
  - VMDEV-3
priority: low
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev doctor` to diagnose system requirements and configuration.

**Command:** `vmdev doctor`

**Checks:**
- Nix installation and version
- KVM availability and permissions
- Required tools (git, ssh, zellij)
- Templates directory
- Config file validity
- Disk space
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Check: Nix installed and version >=2.10
- [ ] #2 Check: KVM available (/dev/kvm exists and readable)
- [ ] #3 Check: git, ssh, zellij in PATH
- [ ] #4 Check: Templates directory exists with templates
- [ ] #5 Check: Config file valid YAML
- [ ] #6 Check: Sufficient disk space (>10GB recommended)
- [ ] #7 Each check shows ✓ or ✗ with status
- [ ] #8 Suggestions provided for failed checks
- [ ] #9 Returns exit code 0 if all pass, 1 if any fail
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for each check
- [ ] #2 Unit test for suggestion generation
- [x] #3 make build compiles successfully
- [x] #4 go test ./... passes
<!-- DOD:END -->
