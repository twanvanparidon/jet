---
status: deprecated
date: 2026-11-28
---

# Serialize watch runs in jet

## Context and problem statement

In watch mode, go-task interrupts a running command when files change. `serial.sh` works around this with a lock file and a background job, so every change syncs one run at a time. Should jet own this?

## Considered options

- Built in: jet queues watch triggers and runs them one at a time.
- Leave it out; projects keep `serial.sh`.

## Decision outcome

Chosen option: built in, because jet controls the executor (see [ADR 0001](0001-embed-go-task-and-charm-libraries.md)) and can queue in process instead of using locks on disk.

### Consequences

- Good, because `serial.sh` disappears.
- Good, because output of runs never overlaps.
- Bad, because this differs from plain `task --watch`, which interrupts; the same Taskfile behaves differently under each tool.
- Neutral, because changes that arrive during a run collapse into one follow-up run.
