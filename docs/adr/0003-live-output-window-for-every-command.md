---
status: superseded by ADR 0012
date: 2026-11-28
---

# Show every command in a live output window

## Context and problem statement

Today each long command is wrapped by hand: `{{.RUN}} "Creating cluster" k3d cluster create ...`. This repeats `run.sh` in every project and couples Taskfiles to it. How does jet decide what gets the window?

## Decision drivers

- Taskfiles carry no UI hints.
- Failures stay readable.

## Considered options

- Wrap every command automatically.
- Opt-in hint per task or command in the Taskfile.
- List the wrapped tasks in `jet.yml`.

## Decision outcome

Chosen option: wrap every command, because it removes all wrapping from Taskfiles and needs no config.

### Consequences

- Good, because `RUN` vars and `run.sh` disappear from Taskfiles.
- Bad, because titles come from the task, not a hand-written phrase; the title is the task `desc`, with a step counter for tasks with several commands.
- Neutral, because interactive tasks (`interactive: true`) and runs without a TTY get plain output, as `run.sh` does today.

## Pros and cons of the options

### Opt-in hint

- Good, because titles can be hand-written.
- Bad, because every Taskfile needs the hints again.

### List in `jet.yml`

- Good, because Taskfiles stay clean.
- Bad, because config and Taskfile drift apart.
