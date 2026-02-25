---
id: FC-11
title: Implement VM management commands
status: To Do
assignee: []
created_date: '2026-02-24 21:10'
updated_date: '2026-02-24 21:55'
labels: []
milestone: m-2
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Implement list command
In cmd/list.go:
- Scan ~/vmdev/vms/ directory
- For each directory with config.json:
  - Read name, status (running/stopped), template
- Display in table format

### Step 2: Implement delete command
In cmd/delete.go:
- Check if VM is running -> error
- Confirm deletion: `rm -rf ~/vmdev/vms/{name}/`

### Step 3: Implement ssh command
In cmd/ssh.go:
- Read SSH port from config
- Exec: `ssh -p {port} vmdev@localhost`
- Pass through tty for interactive session

### Step 4: Implement info command
In cmd/info.go:
- Read full config.json
- Show: name, template, vcpus, memory, ports, created, last_boot, status

### Step 5: Document all commands
- Add command help text for each
- Document usage in ~/vmdev/docs/usage/*.md

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `vmdev list` shows all VMs with name, status, template
- [ ] #2 `vmdev delete myvm` removes VM after confirmation
- [ ] #3 `vmdev ssh myvm` opens SSH session
- [ ] #4 `vmdev info myvm` shows detailed VM info
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->
<!-- AC:END -->
