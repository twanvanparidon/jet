# CLI

The CLI is jet's entry point. It decides whether a call is a jet command, a task run or a picker session, then hands off.

## Serves

- A drop-in for `task`: task arguments pass through unchanged ([ADR 0002](../adr/0002-drop-in-replacement-for-task-cli.md)).
- jet's own commands: `init`, `add`.

## Flow

1. Bare `jet` goes to the [picker](picker.md).
2. A jet command goes to its component, such as [scaffold](scaffold.md).
3. Anything else is a task run through the [runner](runner.md).

Exact commands and flags: [reference/cli.md](../reference/cli.md).
