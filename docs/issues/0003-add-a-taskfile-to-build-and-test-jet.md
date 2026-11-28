---
id: 3
title: Add a Taskfile to build and test jet
kind: task
status: done
created: 2026-11-28
labels: [build]
---

## What
Add a root `Taskfile.yml` with `build`, `test`, `lint` and `index` tasks. `index` runs `npx -y gitnexus@1.6.12 analyze --index-only --embeddings`.

## Why
jet is built with the tool it wraps; once the picker works, these run through `jet` ([ADR 0011](../adr/0011-wrap-the-task-binary.md)).

## Done when
- [x] `task build`, `task test`, `task lint` and `task index` work.
- [x] Each task has a `desc`, so the picker shows it ([ADR 0006](../adr/0006-show-tasks-that-have-a-desc.md)).

## Comments

### 2026-11-28, Claude
Added [Taskfile.yml](../../Taskfile.yml). `build` stamps the version from `git describe` and skips when sources are unchanged; `test` passes `CLI_ARGS` on (`task test -- -run TestParse`); `lint` is `gofmt -l` plus `go vet`, so no extra linter is needed yet. The [README](../../README.md#development) lists the tasks.

### 2026-11-28, Claude
Done in f7a108a, merged into `main`.
