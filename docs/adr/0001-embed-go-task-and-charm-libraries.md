---
status: superseded by ADR 0011
date: 2026-11-28
---

# Embed go-task and the Charm libraries

## Context and problem statement

jet combines go-task and gum. Both are written in Go. Should jet call their binaries or link them in as libraries?

## Decision drivers

- One install, no runtime dependencies.
- Control over output and prompts, which the binaries only expose through flags.
- Taskfiles must keep working with plain `task`.

## Considered options

- Embed go-task (`github.com/go-task/task/v3`) and the Charm libraries gum is built on (`bubbletea`, `lipgloss`, `huh`).
- Shell out to the `task` and `gum` binaries.
- Shell out to `task`, render UI with the Charm libraries.

## Decision outcome

Chosen option: embed both, because it gives a single binary and direct access to the task executor's output streams, prompts and variables.

### Consequences

- Good, because users install one binary.
- Good, because jet can hook into each command run instead of parsing CLI output.
- Bad, because jet pins a go-task version; Taskfile features newer than that version need a jet release.
- Bad, because go-task's Go API is not a stable public contract; upgrades may need code changes.
- Neutral, because shell commands that call `task` would find no binary; jet puts a `task` shim on `PATH` that points to itself.

## Pros and cons of the options

### Embed both

- Good, because there are no runtime dependencies.
- Good, because the UI and the executor share one process.
- Bad, because of the version coupling above.

### Shell out to both binaries

- Good, because it is the least code.
- Bad, because `task` and `gum` stay required on every machine.
- Bad, because output can only be wrapped from outside, like `run.sh` does today.

### Shell out to `task`, native UI

- Good, because users keep their own `task` version.
- Bad, because `task` stays a dependency and hooks are limited to CLI output.
