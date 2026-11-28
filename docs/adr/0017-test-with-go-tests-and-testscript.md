---
status: accepted
date: 2026-11-28
---

# Test with Go tests and testscript, not BDD

## Context and problem statement

The reference docs ([`docs/reference/`](../reference/cli.md)) are jet's spec. Every rule there needs a test, so a change that breaks one fails before it merges. Which kind of test suite holds jet to that spec?

## Decision drivers

- Tests read like the spec: a command, its output, its exit code.
- Runs with `go test ./...`, no extra tooling.
- Readers are the maintainer and agents, not non-developers.

## Considered options

- Go unit tests plus end-to-end scripts with `testscript` (`github.com/rogpeppe/go-internal/testscript`).
- BDD with Gherkin feature files and `godog`.
- Go unit tests only.

## Decision outcome

Chosen option: Go tests plus `testscript`, because each script runs the real `jet` binary against a fixture Taskfile and asserts output and exit code in a few readable lines, the way Go tests its own CLI.

```
exec jet -- build
stdout 'built'
! stderr .
```

- Unit tests with table cases and golden files cover parsers, such as the output stream parser.
- Scripts in `testdata/script/` cover behavior from the reference docs; each feature issue adds scripts for the rules it implements.

### Consequences

- Good, because scripts map one to one onto reference rules.
- Good, because there is no step-definition layer to maintain.
- Bad, because there are no business-readable feature files; nobody needs them here.
- Neutral, because tests that need a pseudo-terminal may need a custom `testscript` command.

## Pros and cons of the options

### BDD with `godog`

- Good, because Gherkin scenarios read as plain sentences.
- Bad, because every sentence needs a step definition in Go, a second layer to keep in sync.

### Unit tests only

- Bad, because they never run the binary, so argument passthrough, exit codes and terminal behavior go untested.
