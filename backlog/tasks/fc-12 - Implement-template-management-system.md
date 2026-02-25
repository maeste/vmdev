---
id: FC-12
title: Implement template management system
status: To Do
assignee: []
created_date: '2026-02-24 21:10'
updated_date: '2026-02-24 21:55'
labels: []
milestone: m-3
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Define Template config struct
In pkg/config/template.go:
- TemplateConfig struct: Name, Description, VCPUs, Memory, DiskSize

### Step 2: Implement template list
In cmd/template/list.go:
- Scan ~/vmdev/templates/ directory
- For each template directory:
  - Read config.yml if exists
  - Display name, description, vcpus, memory

### Step 3: Implement template create
In cmd/template/create.go:
- Take template name as argument
- Copy ~/.claude/ to ~/vmdev/templates/{name}/
- Create config.yml with defaults

### Step 4: Implement template show
In cmd/template/show.go:
- Display template's config.yml
- List files in .claude/ directory

### Step 5: Implement template delete
In cmd/template/delete.go:
- Remove ~/vmdev/templates/{name}/

### Step 6: Document all commands
- Add command help text for each
- Document usage in ~/vmdev/docs/usage/template-*.md

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `vmdev template list` shows all templates
- [ ] #2 `vmdev template create work` creates template from ~/.claude/
- [ ] #3 `vmdev template show work` displays template config
- [ ] #4 `vmdev template delete work` removes template
<!-- SECTION:DESCRIPTION:END -->

<!-- AC:END -->
<!-- AC:END -->
