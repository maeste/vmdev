---
id: FC-13
title: Implement config sync system
status: To Do
assignee: []
created_date: '2026-02-24 21:10'
updated_date: '2026-02-24 21:55'
labels: []
milestone: m-3
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Implement config injection at create
In cmd/create.go:
- On `vm create`: copy template's .claude/ to VM directory

### Step 2: Implement config injection at start
In cmd/start.go:
- On `vm start`: inject credentials via SSH env vars

### Step 3: Implement auto-save on stop
In cmd/stop.go:
- On `vm stop`: optionally sync VM .claude/ to local storage
- Add flag `--save` to enable

### Step 4: Implement vm publish command
In cmd/publish.go:
- Take VM name as argument
- Read VM's current .claude/ directory
- Copy to template directory, overwriting
- Update template config if needed
- Support flags: `--template` (default: VM's template)

### Step 5: Document the command
- Add command help text
- Document usage in ~/vmdev/docs/usage/publish.md

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `vmdev publish myvm` syncs VM .claude/ to template
- [ ] #2 Template updates persist after publish
- [ ] #3 Create from template gets latest config
- [ ] #4 Config injection works at start time
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->
<!-- AC:END -->
