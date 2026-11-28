---
status: accepted
date: 2026-11-28
---

# Run task in a pseudo-terminal

## Context and problem statement

jet reads `task`'s output to draw windows ([ADR 0012](0012-window-per-task-from-the-output-stream.md)). go-task only treats a run as interactive when both stdin and stdout are terminals (checked on v3.53.1). With stdout on a pipe, `prompt:` fails with a "no terminal" error, `--interactive` stops asking for vars, and `interactive: true` commands get no terminal. How does jet read the output without breaking those?

## Considered options

- Run `task` in a pseudo-terminal (`creack/pty`).
- Read stdout through a pipe and pass `--yes` for prompts.
- Read the Taskfile ahead of time and skip windows for tasks with prompts.

## Decision outcome

Chosen option: pseudo-terminal, because `task` and every command it runs behave as in a normal terminal, and jet still reads the stream.

jet sorts each line of the stream:

| Line | jet does |
| --- | --- |
| `[prefix] ...` | adds it to that task's window |
| `task: ...` log line | updates window state (started, finished, failed) |
| anything else (prompts, editors, TUIs) | pauses windows, passes output and keystrokes through until the next task event |

### Consequences

- Good, because `prompt:`, `--interactive` and `interactive: true` work unchanged.
- Bad, because commands in prefixed tasks still write to a pipe, so tools drop their colors inside windows; jet sets `FORCE_COLOR=1` and `CLICOLOR_FORCE=1` for tools that honor them.
- Good, because stdout and stderr arrive as one ordered stream, so a `finished` line never overtakes a task's last output.
- Bad, because jet must forward terminal size changes and raw keystrokes.
- Neutral, because Windows needs ConPTY; macOS and Linux come first.

## Pros and cons of the options

### Pipe and `--yes`

- Good, because it is simple.
- Bad, because it silently confirms every `prompt:`, such as deleting a cluster.

### Read the Taskfile ahead of time

- Bad, because jet would reimplement Taskfile parsing, includes and templating.
