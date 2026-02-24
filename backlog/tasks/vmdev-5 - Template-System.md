---
id: VMDEV-5
title: Template System
status: Done
assignee: []
created_date: '2026-02-20 21:50'
updated_date: '2026-02-21 00:55'
labels:
  - templates
  - nix
  - core
milestone: m-0
dependencies:
  - VMDEV-2
  - VMDEV-3
references:
  - vmdev-spec/templates/
  - vmdev-spec/examples/generated-flake.nix
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement template discovery, loading, and composition for Nix module templates.

This task creates the template package that handles Nix template composition. Templates are composed in order: base → runtime(s) → AI provider → layout.

**References:**
- vmdev-spec/templates/ - Template examples (base, runtimes, ai-providers)
- vmdev-spec/examples/generated-flake.nix - Example of composed templates
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 template.Discover() scans templates directory for available templates
- [ ] #2 Templates categorized by type: base, runtimes, ai-providers, zellij-layouts
- [ ] #3 template.Load(name) reads Nix template file from disk
- [ ] #4 template.Compose(config) generates list of template references for flake.nix
- [ ] #5 Composition order: base → runtimes → ai-provider → layout
- [ ] #6 Clear error messages for missing or invalid templates
- [ ] #7 Support for template metadata (description, requirements)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit tests for template discovery
- [ ] #2 Unit tests for template loading with valid and missing templates
- [ ] #3 Unit tests for composition order verification
- [ ] #4 Integration test with example templates from vmdev-spec/templates/
- [ ] #5 Test coverage >75% for template package
<!-- DOD:END -->
