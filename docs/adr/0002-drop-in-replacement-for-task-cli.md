---
status: accepted
date: 2026-11-28
---

# Make jet a drop-in replacement for the task CLI

## Context and problem statement

Users already know `task` and its flags. How much of that CLI should jet cover?

## Considered options

- Drop-in: `jet <task> [flags]` accepts the same flags as `task`; bare `jet` opens the picker.
- Picker and run only; advanced use goes through plain `task`.

## Decision outcome

Chosen option: drop-in, because users should not need to switch tools for `--watch`, `--dry` or CLI vars; jet passes them to `task` unchanged ([ADR 0011](0011-wrap-the-task-binary.md)).

### Consequences

- Good, because `alias task=jet` works.
- Good, because new go-task flags work without a jet release.
- Bad, because jet's own flags (`--plain`, `--all`) must not clash with future go-task flags.
- Neutral, because jet's own commands (`init`, `add`) share the namespace with task names; jet commands win, and `jet -- <task>` runs a task with the same name.
