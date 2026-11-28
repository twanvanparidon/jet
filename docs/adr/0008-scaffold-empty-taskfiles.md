---
status: accepted
date: 2026-11-28
---

# Scaffold empty Taskfiles

## Context and problem statement

`jet init` and `jet add <category>` set up Taskfiles. Should `add` bring in ready-made tasks?

## Considered options

- Empty scaffold: create a blank `.taskfiles/<category>.yml` and include it in the root.
- Remote catalog: fetch curated Taskfiles from a git repo.
- Built-in templates embedded in the binary.

## Decision outcome

Chosen option: empty scaffold, because it keeps jet free of task content to maintain, and the layout it creates is the part worth automating.

`jet init` only writes a minimal root `Taskfile.yml`. It creates no jet config.

### Consequences

- Good, because there is nothing to version or host.
- Bad, because users still write the tasks themselves.
- Neutral, because a catalog can be added later behind the same command.
