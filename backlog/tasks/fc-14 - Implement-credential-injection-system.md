---
id: FC-14
title: Implement credential injection system
status: To Do
assignee: []
created_date: '2026-02-24 21:11'
updated_date: '2026-02-24 21:55'
labels: []
milestone: m-4
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Define credentials config
In pkg/config/credentials.go:
- Credentials struct: API keys, tokens
- Support loading from YAML or env vars

### Step 2: Create credential storage
- Create ~/vmdev/credentials/ directory (0700 permissions)
- Store API keys as files: ~/vmdev/credentials/anthropic, etc.
- Or use YAML config: ~/vmdev/config.yml

### Step 3: Implement credential injection
In cmd/start.go:
- Read credentials from host config
- On `vm start`, after VM boots:
- SSH into VM and set environment variables
- Ensure credentials are NOT written to VM disk

### Step 4: Per-VM credential mapping
- Each VM config can specify which credentials to inject
- Allow different VMs to use different API keys

### Step 5: Document the system
- Create ~/vmdev/docs/usage/credentials.md with:
  - How to configure credentials
  - How to assign to VMs
  - Security considerations

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Credentials stored securely on host (0600)
- [ ] #2 `vm start` injects credentials into VM environment
- [ ] #3 Credentials NOT written to VM disk
- [ ] #4 Different VMs can use different credentials
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->
<!-- AC:END -->
