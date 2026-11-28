---
status: accepted
date: 2026-11-28
---

# Wrap the task binary

Supersedes [ADR 0001](0001-embed-go-task-and-charm-libraries.md).

## Context and problem statement

ADR 0001 chose to embed go-task as a library. The hooks jet needs turned out to be in go-task's `internal/` packages (checked on v3.53.1): the output interface takes an internal type, the watch loop is unexported, prompts and flag parsing are internal. Patching go-task is not an option.

jet's purpose is visuals and smart display of large task sets, not changing how tasks run. How does jet talk to go-task?

## Decision drivers

- No changes to go-task.
- Depend only on interfaces go-task has to keep stable.
- Run behavior stays go-task's.
- Plain `task` only needs to serve CI and AI agents, which want no styling or hiding.

## Considered options

- Wrap the `task` binary.
- Switch to another runner, such as `just` or `mise` tasks.
- Embed go-task as a library (ADR 0001).

## Decision outcome

Chosen option: wrap the `task` binary, because its CLI and JSON output are public contracts that Taskfiles, CI and editor integrations already rely on.

jet uses:

| Need | Interface |
| --- | --- |
| Task list for the picker | `task --list-all --json --nested --no-status` |
| Live output per task | `TASK_OUTPUT=prefixed` ([ADR 0015](0015-nested-windows-for-shell-task-calls.md)) |
| Task start, finish and failure | `TASK_VERBOSE=true` log lines |
| Missing required vars | `task --interactive` |
| Prompts, colors and interactive commands | a pseudo-terminal ([ADR 0013](0013-run-task-in-a-pseudo-terminal.md)) |
| Everything else | arguments passed to `task` unchanged |

### Consequences

- Good, because jet never changes run behavior; `prompt:`, `requires` and watch stay go-task's.
- Good, because jet works with whatever `task` version is installed, within the interfaces above.
- Bad, because `task` is a runtime dependency again; gum is still gone.
- Bad, because `--verbose` log lines are a weaker contract than the JSON listing; tests run against several `task` versions to catch changes.
- Neutral, because `--no-status` keeps the listing fast; without it go-task runs every task's `status:` checks.
- Neutral, because ADR 0007 (serialize watch runs) and ADR 0009 (jet prompts) no longer apply.

## Pros and cons of the options

### Switch runners

- Good, because `just` and `mise` expose task data as JSON too.
- Bad, because both already ship a picker (`just --choose`, `mise run`), so jet adds little.
- Bad, because existing Taskfiles would need migrating.

### Embed go-task

- Good, because there would be no runtime dependency.
- Bad, because the needed hooks are internal; see the context above.
