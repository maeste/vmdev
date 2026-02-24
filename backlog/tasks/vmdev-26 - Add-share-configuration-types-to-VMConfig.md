---
id: VMDEV-26
title: Add share configuration types to VMConfig
status: Done
assignee: []
created_date: '2026-02-21 13:11'
updated_date: '2026-02-21 13:34'
labels:
  - vmdev
  - feature
  - config
dependencies: []
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Add ShareConfig and ClaudeShareConfig types to the VM configuration to support per-VM shared directories including Claude config directories
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ShareConfig struct added to pkg/types/types.go with Source, MountPoint, Tag, Proto, ReadOnly fields
- [x] #2 ClaudeShareConfig struct added to pkg/types/types.go with Template and Source fields
- [x] #3 VMConfig updated to include Shares []ShareConfig and Claude *ClaudeShareConfig fields
- [x] #4 Code compiles without errors after types addition
<!-- AC:END -->
