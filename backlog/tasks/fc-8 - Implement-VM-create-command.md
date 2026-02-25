---
id: FC-8
title: Implement VM create command
status: To Do
assignee: []
created_date: '2026-02-24 21:10'
updated_date: '2026-02-24 21:54'
labels: []
milestone: m-2
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Define VM config struct
Create pkg/config/vm.go with VMConfig struct containing:
- Name, Template, VCPUs, Memory, SSHPort, Created, LastBoot

### Step 2: Implement create command
In cmd/create.go:
- Parse flags: --template, --vcpus, --memory
- Validate template exists
- Copy template .claude/ to ~/vmdev/vms/{name}/
- Generate unique SSH port (find free port starting from 2222)
- Create config.json
- Create rootfs copy (or use overlay)

### Step 3: Handle errors
- Error if VM name already exists
- Error if template not found
- Proper error messages

### Step 4: Document the command
- Add command help text
- Document usage in ~/vmdev/docs/usage/create.md

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `vmdev create myvm --template sandbox` creates VM in ~/vmdev/vms/myvm/
- [ ] #2 VM config.json is created with unique port
- [ ] #3 Template .claude/ is copied to VM
- [ ] #4 Error if VM name already exists
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->
<!-- AC:END -->
