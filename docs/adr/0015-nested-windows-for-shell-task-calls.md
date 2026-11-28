---
status: superseded by ADR 0020
date: 2026-11-28
---

# Nest windows for task calls from shell commands

## Context and problem statement

Tasks call other tasks from shell commands, often after a check (`task flux:install` when Flux is missing). Those nested `task` processes would print plain output into the calling task's window, so their steps are not visible. Can jet show them as their own windows without wrapping the call?

## Considered options

- Set go-task's config through the environment; nested `task` processes inherit it.
- Put a `task` shim on `PATH` that reports back to the parent jet.
- Leave nested output in the calling task's window.

## Decision outcome

Chosen option: the environment, because go-task reads `TASK_OUTPUT` and `TASK_VERBOSE` itself, so nested runs emit the same events with no shim and no extra process talking to jet.

jet starts `task` with `TASK_OUTPUT=prefixed` and `TASK_VERBOSE=true` instead of flags. A nested run's lines arrive inside its parent's prefix, so the prefix chain gives the nesting:

```
task: "flux:up" started
[flux:up] task: "flux:install" started
[flux:up] [flux:install] ✔ install finished
[flux:up] task: "flux:install" finished
task: "flux:up" finished
```

`flux:install` gets a window nested under `flux:up`. Verified on go-task 3.53.1 with `creack/pty`.

### Consequences

- Good, because the verify-then-call pattern shows each step.
- Good, because it works at any depth.
- Bad, because a nested `task` has no terminal, so a nested `prompt:` or `--interactive` fails with a "no terminal" error; this is go-task's behavior and jet cannot change it.
- Neutral, because a `TASK_OUTPUT` or `TASK_VERBOSE` the user set themselves is overridden while jet draws windows.
