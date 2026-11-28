---
id: 3
title: Add a Taskfile to build and test jet
kind: task
status: open
created: 2026-11-28
labels: [build]
---

## What
Add a root `Taskfile.yml` with `build`, `test`, `lint` and `index` tasks. `index` runs `npx -y gitnexus@1.6.12 analyze --index-only --embeddings`.

## Why
jet is built with the tool it wraps; once the picker works, these run through `jet` ([ADR 0011](../adr/0011-wrap-the-task-binary.md)).

## Done when
- [ ] `task build`, `task test`, `task lint` and `task index` work.
- [ ] Each task has a `desc`, so the picker shows it ([ADR 0006](../adr/0006-show-tasks-that-have-a-desc.md)).

## Comments
