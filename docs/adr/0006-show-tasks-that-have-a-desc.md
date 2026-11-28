---
status: accepted
date: 2026-11-28
---

# Show only tasks that have a desc

## Context and problem statement

All Taskfiles stay included in the root so tasks can call each other (`cluster:init` calls `k3d:up`). Helper tasks like `k3d:create` are rarely run by hand and clutter the picker. How do they get out of the way?

## Decision drivers

- Shell calls like `task flux:install` keep working; they allow branching and run-time parameters.
- Taskfiles look the same under plain `task`.
- No jet config for it.

## Considered options

- Picker shows only tasks with a `desc`, the same rule as `task --list`.
- A `hide` list of globs in a project `jet.yml`.
- go-task's `internal: true`.
- `internal: true`, with jet's `task` shim allowing internal calls during a jet run.

## Decision outcome

Chosen option: tasks with a `desc`, because go-task already uses that rule, so it needs no config and matches plain `task --list`.

A helper task leaves out `desc` and can describe itself in `summary:` instead.

### Consequences

- Good, because a helper still runs by name (`jet k3d:create`) and from shell commands.
- Good, because there is nothing to configure.
- Bad, because a helper cannot have a one-line `desc` without showing up.
- Neutral, because `--all` shows every task, like `task --list-all`.

## Pros and cons of the options

### `hide` in `jet.yml`

- Good, because helpers keep their `desc`.
- Bad, because it adds a project file for what `desc` already expresses.

### `internal: true`

- Good, because go-task enforces it.
- Bad, because `task x` from a shell command fails with `Task "x" is internal`; only `task:` and `deps` calls work (tested on go-task 3.53.1).

### `internal: true` with the shim

- Good, because shell calls work under jet.
- Bad, because the same Taskfile breaks under plain `task`.
