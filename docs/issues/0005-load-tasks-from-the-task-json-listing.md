---
id: 5
title: Load tasks from the `task` JSON listing
kind: feature
status: done
created: 2026-11-28
labels: [picker]
---

## Problem
The picker needs every task's name, `desc`, `summary` and category.

## Proposal
Run `task --list-all --json --nested --no-status` and parse it into categories and tasks ([ADR 0011](../adr/0011-wrap-the-task-binary.md)). Categories are the first name segment, as in [ADR 0010](../adr/0010-step-the-picker-by-category.md).

## Done when
- [x] Nested namespaces parse into categories, including root tasks with a colon such as `cluster:init`.
- [x] `--no-status` is always passed, so no `status:` checks run.
- [x] Errors from `task` (no Taskfile, invalid YAML) are shown as is.
- [x] Unit tests use golden JSON from a fixture Taskfile.

## Comments

### 2026-11-28, Claude
[`tasks.Load`](../../internal/tasks/tasks.go) runs the listing and [`tasks.Parse`](../../internal/tasks/tasks.go) splits it into root tasks and categories, flattening deeper namespaces into their first segment (`k8s:lint:render` is in `k8s`). The [fixture](../../internal/tasks/testdata/fixture/Taskfile.yml) covers includes, a root task with a colon, an alias, an internal task (task leaves it out) and a `status:` that must not run.

Tests in [tasks_test.go](../../internal/tasks/tasks_test.go): the raw JSON is a golden file with absolute paths replaced by `$FIXTURE`, so parsing is tested without `task` installed. A failed listing returns `*tasks.Error` with task's exit code and stderr; the [picker](0006-pick-a-task-from-a-fuzzy-menu.md) prints that stderr as is.

### 2026-11-28, Claude
Done in 7aa386c, merged into `main`.
