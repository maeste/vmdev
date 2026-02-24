---
id: VMDEV-18
title: Secrets Management
status: Done
assignee: []
created_date: '2026-02-20 21:57'
updated_date: '2026-02-21 13:20'
labels:
  - security
  - secrets
  - claude
milestone: m-2
dependencies:
  - VMDEV-6.1
references:
  - vmdev-spec/templates/ai-providers/claude-sonnet.nix
priority: low
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement secure API key management for VMs.

**Security Model:**
- Secrets stored in ~/.vmdev/secrets/
- Per-VM secrets supported
- Secrets never logged or exposed in error messages
- Optional encryption at rest (future)

**Implementation Notes:**
- Read secrets during VM creation
- Inject into Nix configuration securely
- Support environment variable injection
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Secrets directory at ~/.vmdev/secrets/
- [ ] #2 API keys read from files (anthropic.key, openai.key)
- [ ] #3 Secrets injected into Nix config without exposure
- [ ] #4 Secrets never appear in logs
- [ ] #5 Secret files have restrictive permissions (0600)
- [ ] #6 vmdev info does not show secret values
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Security audit of secret handling
- [ ] #2 Unit tests for secret injection
- [ ] #3 No secrets in any test output
- [ ] #4 make build compiles successfully
- [ ] #5 go test ./... passes
- [ ] #6 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
