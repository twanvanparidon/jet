# Issues

Every issue is one Markdown file in this folder. No issue tracker, no git provider.

## Files

Name each file `NNNN-slug.md`, numbered from `0001`: `0003-picker-cancel-exits-zero.md`. The slug is the title in lowercase with hyphens.

```markdown
---
id: 3
title: Picker cancel exits with code 1
kind: bug          # bug | feature | task
status: open       # open | active | done | dropped
created: 2026-11-28
labels: [picker]   # optional
---

## What happened
...

## Comments

### 2026-11-28, Claude
Reproduced with `jet` then Esc; exit code is `1`.
```

## Body

Use the sections of the kind:

| Kind | Sections |
| --- | --- |
| Bug | What happened, Expected, Steps to reproduce, Environment (optional), Logs (optional) |
| Feature | Problem, Proposal, Alternatives (optional), Done when |
| Task | What, Why (optional), Done when |

## Links

Link what an issue is about with relative Markdown links: code files, ADRs, components and other issues. Readers and agents follow the links from an issue to what it is about, and from a file back to its issues with a search for its path. Names in backticks alone lead nowhere.

```markdown
[`Pick`](../../internal/picker/picker.go) returns `ErrCancelled`; see [ADR 0010](../adr/0010-step-the-picker-by-category.md) and [issue 0002](0002-picker-steps.md).
```

- Link each file once, where it first matters; repeats add nothing.
- Links reach files, not functions; name the function in the link text.
- Use paths relative to the issue file, never URLs to a git provider.
- Comments follow the same rule: link files a finding is about.

## Comments

Append under `## Comments`, oldest first. Each comment gets a `### <date>, <author>` heading. Never edit someone else's comment; add a new one. Agents add comments during a session to record findings and decisions.

## Status

- `open`: not started.
- `active`: someone is on it; a branch exists.
- `done`: merged. Add a last comment with the commit or PR.
- `dropped`: not doing it. Add a last comment with the reason.

## Branches and commits

Use the id in the branch: `feature/3-picker-steps`, `bugfix/3-picker-cancel-exit-code`. In commit and PR bodies, refer to the issue by path: `Closes docs/issues/0003-picker-cancel-exits-zero.md`.
