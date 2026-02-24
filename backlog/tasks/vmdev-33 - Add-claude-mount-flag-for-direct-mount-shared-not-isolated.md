---
id: VMDEV-33
title: 'Add --claude-mount flag for direct mount (shared, not isolated)'
status: Done
assignee: []
created_date: '2026-02-21 14:08'
updated_date: '2026-02-21 14:17'
labels:
  - vmdev
  - feature
  - cli
dependencies: []
priority: medium
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Add a new --claude-mount flag to the 'vm create' command that allows users to explicitly request a direct mount of a Claude config directory. This is the inverse of the default copy behavior - the VM directly accesses the host's directory with no isolation. Useful for development workflows where immediate synchronization is desired.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Add --claude-mount flag to vm create command
- [ ] #2 Flag accepts a path argument (e.g., --claude-mount or --claude-mount=/path)
- [ ] #3 When used, directly mounts the path via virtiofs (no copy)
- [ ] #4 Changes are immediately reflected on host (shared, not isolated)
- [ ] #5 Mutually exclusive with --claude-template and --claude-config
- [ ] #6 Update help text to document new flag with examples
<!-- AC:END -->
