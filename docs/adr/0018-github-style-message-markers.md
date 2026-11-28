---
status: accepted
date: 2026-11-28
---

# Mark messages GitHub style

Supersedes [ADR 0004](0004-plain-text-messages-styled-by-jet.md).

## Context and problem statement

ADR 0004 let tasks print `info:`, `warn:`, `error:` and `done:` lines for jet to style. Two problems turned up ([issue 16](../issues/0016-decide-whether-to-keep-the-error-prefix.md)):

- Tools like kubectl print `error: ...` themselves, so their output would be styled as a message.
- `- echo "info: done"` is invalid YAML: the `: ` makes it a map. Every message line would need extra quoting: `- 'echo "info: done"'`.

Which marker do tasks print instead?

## Decision drivers

- Plain YAML: no quoting for a message line.
- No clash with what tools print.
- Still readable under plain `task`, in CI and for AI agents.

## Considered options

- GitHub Actions workflow command syntax: `::notice::`, `::warning::`, `::error::`, plus jet's `::done::`.
- The ADR 0004 prefixes without `error:`.
- The ADR 0004 prefixes as designed.

## Decision outcome

Chosen option: GitHub-style markers, because `::` is followed by a letter, not a space, so YAML reads the line as a plain command, and tools don't print it by accident.

```yaml
cmds:
  - echo ::notice::Cluster {{.CLUSTER_NAME}} is already running
  - echo ::warning::No age key found, creating one
  - echo ::error::Flux is not installed
  - echo ::done::Cluster is ready
```

Parameters after the name are allowed and ignored, as in GitHub Actions: `::notice title=Flux::In sync`. The exact styles are in [reference/output.md](../reference/output.md).

### Consequences

- Good, because message lines need no quoting.
- Good, because in GitHub Actions `::notice::`, `::warning::` and `::error::` become annotations without jet.
- Bad, because the markers are less readable than `info:` in a plain log.
- Neutral, because `::done::` is not a GitHub command; GitHub prints it as is.
