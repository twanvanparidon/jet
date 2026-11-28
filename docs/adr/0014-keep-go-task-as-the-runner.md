---
status: accepted
date: 2026-11-28
---

# Keep go-task as the runner

## Context and problem statement

jet is a visual layer over a task runner ([ADR 0011](0011-wrap-the-task-binary.md)). Now that jet no longer embeds go-task, any runner with a usable CLI could sit underneath. Which runner fits best?

## Decision drivers

What jet reads from the runner:

- A machine-readable task list with descriptions and grouping, for the picker.
- A way to keep helper tasks out of the picker while others can call them.
- Live output tagged per task, plus start and end of each task, for windows.
- Declared inputs (required vars, confirmations) the runner can ask for itself.
- Split files that call each other, for categories.

## Considered options

- go-task
- just
- mise tasks
- make
- Mage

## Decision outcome

Chosen option: go-task, because it is the only one that covers every driver, and existing Taskfiles keep working.

| Driver | go-task | just | mise tasks | make | Mage |
| --- | --- | --- | --- | --- | --- |
| Task list as JSON | `--list-all --json --nested` | `--dump --dump-format json` | `tasks ls --json` | no | no |
| Grouping | namespaces | modules, `[group]` | name prefixes | no | namespaces |
| Helper tasks | no `desc`, `internal` | `[private]` | `hide` | no | unexported |
| Output per task | `--output prefixed` | no | `--output prefix` | `-O`, buffered | no |
| Task start and end | `--verbose` | no | partly, through output modes | no | no |
| Inputs | `requires`, `prompt:` | parameters, `[confirm]` | usage specs | `VAR=` only | function args |
| Skip when up to date | `status:`, `sources:` | no | `sources:` | file targets | no |

### Consequences

- Good, because no migration is needed.
- Good, because go-task exposes the most for jet to show.
- Neutral, because jet still talks to go-task through only a few interfaces, so another runner could be added later without redesigning jet.

## Pros and cons of the options

### just

- Good, because recipe parameters give typed inputs and modules give clean categories.
- Bad, because there is no per-recipe output tagging or start and end signal, so windows would mean jet runs each dependency itself.

### mise tasks

- Good, because it covers most drivers and also manages tool versions.
- Bad, because it already ships a picker and output modes, so jet adds little on top.

### make

- Bad, because it has no task list or descriptions, and output is either interleaved or buffered per target.

### Mage

- Bad, because tasks are Go code and the CLI exposes little beyond a plain list.
