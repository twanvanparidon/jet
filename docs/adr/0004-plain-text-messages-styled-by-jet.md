---
status: superseded by ADR 0018
date: 2026-11-28
---

# Style plain text messages in jet

## Context and problem statement

Tasks call `gum log` and `gum style` to report state ("Cluster is ready"). That makes gum a Taskfile dependency. What replaces those calls?

## Considered options

- Tasks print plain lines with a prefix (`info: ...`); jet styles them.
- Tasks call `jet log` and `jet style`.
- Drop the messages; jet reports start, success and failure itself.

## Decision outcome

Chosen option: plain prefixed lines, because they read fine under plain `task` and in CI, and need nothing installed.

### Consequences

- Good, because Taskfiles only use `echo`.
- Good, because message lines are lifted out of the output window and stay on screen.
- Bad, because a command whose normal output happens to start with a prefix gets styled too.

## Pros and cons of the options

### `jet log` subcommands

- Good, because styling is explicit.
- Bad, because jet becomes a Taskfile dependency, the problem gum has.

### Drop the messages

- Good, because it is the least to build.
- Bad, because tasks lose a way to explain what they did, such as where a key was written.
