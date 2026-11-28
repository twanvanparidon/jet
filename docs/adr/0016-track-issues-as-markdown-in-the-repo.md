---
status: accepted
date: 2026-11-28
---

# Track issues as Markdown in the repo

## Context and problem statement

Issues need a home. Agents should read and comment on them during a session, and they should feed the same project context as the code and docs (for example a GitNexus index). Where do issues live?

## Decision drivers

- No dependency on a git provider or planning tool.
- Plain files an agent can read and edit.
- Versioned with the code they describe.

## Considered options

- One Markdown file per issue in `docs/issues/`, by convention.
- Backlog.md: Markdown tasks with a CLI, board and MCP server.
- GitHub issues.
- Tools that store issues outside plain files, like Beads (Dolt) or git-bug (git objects).

## Decision outcome

Chosen option: Markdown files by convention, because it needs no tool, matches how the ADRs work, and keeps the house issue format. The convention is in [`docs/issues/README.md`](../issues/README.md).

### Consequences

- Good, because issues travel with every clone and branch.
- Good, because agents use plain file reads and edits, no API.
- Bad, because there is no board, search UI or notifications.
- Bad, because two branches can pick the same next number; renumber on merge.
- Neutral, because a CLI can come later as Taskfile tasks shown in jet.

## Pros and cons of the options

### Backlog.md

- Good, because it adds a board, web UI and MCP server.
- Bad, because it adds a Node or Bun dependency and its own folder layout, which overlaps with `docs/`.

### GitHub issues

- Good, because of the UI and notifications.
- Bad, because issues live outside the repo and need `gh` and network access.

### Beads, git-bug

- Bad, because issues are not plain Markdown files, so they don't sit with the docs.
