---
id: VMDEV-6.1
title: VM Create Command
status: Done
assignee: []
created_date: '2026-02-20 21:55'
updated_date: '2026-02-21 01:10'
labels:
  - vm
  - command
  - create
milestone: m-0
dependencies:
  - VMDEV-5
references:
  - vmdev-spec/examples/generated-flake.nix
  - vmdev-spec/examples/generated-configuration.nix
parent_task_id: VMDEV-6
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement `vmdev create <name>` command to create a new VM with specified configuration.

This command generates the flake.nix and configuration.nix files, then runs nix build.

**Command:** `vmdev create <name> [--runtime python311,nodejs20] [--ai claude-sonnet] [--vcpu 4] [--memory 4096]`

**Implementation Notes:**
- Parse command flags
- Validate VM name is unique
- Generate flake.nix from template using text/template
- Generate configuration.nix with VM-specific settings
- Save VM config to ~/.vmdev/vms/<name>/config.yaml
- Run `nix build` to compile the VM
- Display colored progress output
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Flags parsed: --runtime (comma-separated), --ai (string), --vcpu (int, default 4), --memory (int, default 4096)
- [ ] #2 VM name validated: alphanumeric with dashes, not already existing
- [ ] #3 flake.nix generated using template.Compose() with correct module references
- [ ] #4 configuration.nix generated with: vcpu, mem, shares, interfaces, forwardPorts
- [ ] #5 VM config saved to ~/.vmdev/vms/<name>/config.yaml
- [ ] #6 nix build command executed in VM directory
- [ ] #7 Colored output: blue for progress, green for success, red for errors
- [ ] #8 Returns exit code 0 on success, 1 on error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit test for flag parsing
- [ ] #2 Unit test for config generation
- [ ] #3 Unit test for nix build execution (mocked)
- [ ] #4 Integration test creating a real VM (optional, may skip in CI)
<!-- DOD:END -->
