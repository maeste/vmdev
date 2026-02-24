---
id: VMDEV-17
title: Skills Directory Management
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 13:20'
labels:
  - skills
  - claude
  - configuration
milestone: m-2
dependencies:
  - VMDEV-6.1
references:
  - vmdev-spec/templates/ai-providers/claude-sonnet.nix
priority: low
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement skills directory mounting and per-VM skill configuration.

Skills are Claude Code capability extensions that can be shared or VM-specific.

**Implementation Notes:**
- Skills directory: ~/.vmdev/skills/
- Mount skills in VM at /mnt/skills
- Support public (shared) and private (per-VM) skills
- Link to ~/.claude-code/skills in VM
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Skills directory created at ~/.vmdev/skills/
- [ ] #2 Public skills mounted in all VMs
- [ ] #3 Per-VM skills supported via --skills flag
- [ ] #4 Skills symlinked to ~/.claude-code/skills in VM
- [ ] #5 Skills listed in vmdev info output
- [ ] #6 Template supports skills configuration
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for skills mounting
- [ ] #2 Integration test with VM
- [ ] #3 make build compiles successfully
- [ ] #4 go test ./... passes
- [ ] #5 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
