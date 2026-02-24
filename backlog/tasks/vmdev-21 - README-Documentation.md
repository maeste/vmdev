---
id: VMDEV-21
title: README Documentation
status: Done
assignee: []
created_date: '2026-02-20 21:58'
updated_date: '2026-02-21 09:30'
labels:
  - documentation
  - readme
milestone: m-3
dependencies: []
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Create comprehensive README.md for the project.

**Sections:**
- Project overview and features
- Prerequisites (Go 1.21+, Nix, KVM)
- Installation (go install, binary download)
- Quick start guide
- Command reference
- Configuration
- Contributing link
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Project overview with key features
- [ ] #2 Prerequisites clearly listed
- [ ] #3 Installation instructions (go install + binary)
- [ ] #4 Quick start with example commands
- [ ] #5 Command reference table
- [ ] #6 Configuration section
- [ ] #7 Link to CONTRIBUTING.md
- [ ] #8 Link to LICENSE
- [ ] #9 Badges (build, coverage, version)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 README renders correctly on GitHub
- [ ] #2 All links work
- [ ] #3 Examples are copy-pasteable
- [ ] #4 make build compiles successfully
- [ ] #5 go test ./... passes
- [ ] #6 Build/test verification done in main conversation (not in subagent)
<!-- DOD:END -->
