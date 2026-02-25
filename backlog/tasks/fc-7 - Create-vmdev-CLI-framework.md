---
id: FC-7
title: Create vmdev CLI framework
status: To Do
assignee: []
created_date: '2026-02-24 21:10'
updated_date: '2026-02-24 21:54'
labels: []
milestone: m-1
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Initialize Go module
- Create project directory: `mkdir -p ~/vmdev`
- Initialize go.mod: `go mod init vmdev`
- Add dependencies: `go get github.com/spf13/cobra@latest github.com/spf13/viper@latest`

### Step 2: Create directory structure
```
vmdev/
├── cmd/
│   ├── root.go
│   ├── create.go
│   ├── start.go
│   ├── stop.go
│   └── ...
├── pkg/
│   ├── config/
│   ├── firecracker/
│   └── template/
├── assets/
│   ├── kernel/
│   └── rootfs/
├── scripts/
├── docs/
│   ├── setup/
│   └── usage/
└── main.go
```

### Step 3: Implement basic CLI structure
- Setup Cobra command hierarchy in cmd/root.go
- Add global flags (verbose, config path)
- Create version command
- Test: `go build -o vmdev && ./vmdev --help`

### Step 4: Create directory layout
- ~/vmdev/templates/
- ~/vmdev/vms/
- ~/vmdev/assets/
- ~/vmdev/scripts/
- ~/vmdev/docs/

### Step 5: Document the project
- Create ~/vmdev/docs/development.md with:
  - Project structure overview
  - How to build
  - How to add new commands
  - Dependencies used

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go build -o vmdev` produces working binary
- [ ] #2 `vmdev --help` shows available commands
- [ ] #3 `vmdev version` works
- [ ] #4 Directory structure created at ~/vmdev/
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->
<!-- AC:END -->
