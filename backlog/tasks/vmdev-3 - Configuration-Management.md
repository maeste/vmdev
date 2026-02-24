---
id: VMDEV-3
title: Configuration Management
status: Done
assignee: []
created_date: '2026-02-20 21:50'
updated_date: '2026-02-21 00:37'
labels:
  - config
  - viper
  - foundation
milestone: m-0
dependencies:
  - VMDEV-2
references:
  - vmdev-spec/docs/QUICKSTART.md
  - vmdev-spec/SPEC.md
priority: high
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement configuration loading, saving, and validation using Viper.

This task creates the config package that manages global vmdev configuration stored in ~/.vmdev/config.yaml.

**References:**
- vmdev-spec/docs/QUICKSTART.md - Config Management section
- vmdev-spec/SPEC.md - Configuration file formats
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 config.Load() reads config from ~/.vmdev/config.yaml using Viper
- [ ] #2 config.Load() returns *types.GlobalConfig and error
- [ ] #3 Missing config file is handled with sensible defaults
- [ ] #4 config.Save() writes config to ~/.vmdev/config.yaml
- [ ] #5 config.Save() creates ~/.vmdev directory if it doesn't exist
- [ ] #6 config.Validate() checks required paths exist
- [ ] #7 config.Validate() validates default values are sensible
- [ ] #8 Clear error messages returned for all failure cases
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Unit tests for Load function cover success, missing file, and parse error cases
- [ ] #2 Unit tests for Save function cover success and permission error cases
- [ ] #3 Unit tests for Validate function cover all validation rules
- [ ] #4 Test coverage >80% for config package
<!-- DOD:END -->
