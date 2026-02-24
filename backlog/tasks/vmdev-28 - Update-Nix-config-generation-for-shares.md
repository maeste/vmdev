---
id: VMDEV-28
title: Update Nix config generation for shares
status: Done
assignee: []
created_date: '2026-02-21 13:11'
updated_date: '2026-02-21 13:50'
labels:
  - vmdev
  - feature
  - nix
dependencies:
  - VMDEV-26
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Update the Nix configuration template to generate microvm.shares block for directory sharing between host and VM
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 configTemplate in vm.go updated to include microvm.shares block
- [x] #2 Share config generation generates correct Nix syntax for virtiofs shares
- [x] #3 Both projects share and claude config share work together in generated config
- [x] #4 Generated configuration.nix is valid NixOS configuration
<!-- AC:END -->
