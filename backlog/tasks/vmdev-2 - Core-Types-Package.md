---
id: VMDEV-2
title: Core Types Package
status: Done
assignee: []
created_date: '2026-02-20 21:50'
updated_date: '2026-02-21 00:22'
labels:
  - types
  - foundation
  - go
milestone: m-0
dependencies: []
references:
  - vmdev-spec/docs/QUICKSTART.md
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Define all core data structures for VM configuration and global settings.

This task creates the foundational types used throughout the application. All other packages will import these types.

**References:**
- vmdev-spec/docs/QUICKSTART.md - Core Types section with code examples
- vmdev-spec/SPEC.md - Configuration file formats
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 VMConfig struct defined with fields: Name, Base, Runtimes ([]string), AIProvider, VCPUs (int), Memory (int), SSHPort (int), Created (time.Time)
- [x] #2 GlobalConfig struct defined with fields: Version, Paths (PathsConfig), Defaults (DefaultsConfig)
- [x] #3 PathsConfig struct defined with fields: Projects, Templates, VMs, Secrets (all string paths)
- [x] #4 DefaultsConfig struct defined with fields: BaseTemplate (string), VCPUs (int), Memory (int)
- [x] #5 All structs have proper yaml tags for serialization
- [x] #6 All structs have Go documentation comments
- [x] #7 pkg/types/types.go file created in correct location
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet ./pkg/types/ passes with no warnings
- [x] #2 Types compile without errors
- [x] #3 godoc generates readable documentation
<!-- DOD:END -->
