---
status: accepted
date: 2026-11-28
---

# Drop GitNexus

## Context and problem statement

GitNexus was set up as a project MCP server, with a `task index` step, so issues, ADRs and code would form one queryable context graph ([ADR 0016](0016-track-issues-as-markdown-in-the-repo.md) named it as an example). After building issues 1 to 16 with it available, does it earn its place?

## Decision drivers

- Lean setup: no tool without a clear gain.
- Nothing the tool writes into the repo uninvited.

## Considered options

- Keep GitNexus.
- Drop it and rely on Markdown links and plain search.

## Decision outcome

Chosen option: drop it, because it was not used while building issues 1 to 16; reading files and searching was faster and more precise. What was found in the trial (GitNexus 1.6.12, macOS arm64):

- Full-text search is off: LadybugDB's `fts` extension download returns 404.
- Vector search falls back to scanning every embedding: the `vector` extension returns 404 too.
- Markdown links become edges to files, not to functions, so the trail from an issue to code stays shallow.
- The prebuilt database binary needs Homebrew's `openssl@3`.
- A plain `gitnexus analyze` writes `CLAUDE.md`, `AGENTS.md` and skills into the repo.

The issue convention keeps its relative links: readers and agents follow them without a tool ([`docs/issues/README.md`](../issues/README.md#links)).

### Consequences

- Good, because the repo has no `.mcp.json`, index task or generated files to keep in sync.
- Neutral, because GitNexus can return when jet is much larger, or once LadybugDB ships its extensions for macOS arm64.
