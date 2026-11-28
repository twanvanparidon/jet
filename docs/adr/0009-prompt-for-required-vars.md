---
status: superseded by ADR 0011
date: 2026-11-28
---

# Prompt for required vars and task prompts

## Context and problem statement

A task like `sops:encrypt` fails with an error when `FILE` is missing. Tasks with `prompt:` ask with a plain y/N. How should jet handle what a task needs before it runs?

## Considered options

- Prompt for vars in `requires: vars:`, and render `prompt:` with jet's UI.
- Also detect binaries a task calls and warn when they are missing.

## Decision outcome

Chosen option: required vars and prompts only, because both are declared in the Taskfile, so jet reads them instead of guessing.

### Consequences

- Good, because `jet sops:encrypt` asks for `FILE` instead of failing.
- Good, because vars with an `enum` get a picker instead of a text field.
- Neutral, because without a TTY jet does not prompt and fails as `task` does.
- Neutral, because binary detection would mean parsing shell commands; it stays out of scope.
