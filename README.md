# jet

jet runs your [go-task](https://taskfile.dev) Taskfiles with a [gum](https://github.com/charmbracelet/gum)-style interface, so the Taskfiles themselves never depend on gum.

```sh
jet                 # pick a task from an interactive menu
jet cluster:init    # run a task, each task in a live output window
jet --watch flux:sync
```

jet wraps the `task` binary. Plain `task` keeps working on the same Taskfiles with plain output, which is what CI and AI agents need.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/twanvanparidon/jet/main/install.sh | sh
```

Installs into `~/.local/bin`; needs [go-task](https://taskfile.dev/installation) 3.45 or newer. Versions, options and releasing: [docs/reference/install.md](docs/reference/install.md).

## What it does

- Needs only `task`; gum is gone.
- Replaces the `default` picker task and `run.sh` wrappers with built-in UI.
- Styles `echo ::notice::...` message lines from tasks.
- Asks for missing required vars through go-task's own `--interactive`.
- Shows tasks that have a `desc`, stepped by category once there are many.
- Scaffolds Taskfiles with `jet init` and `jet add <category>`.

## Docs

- [`docs/adr/`](docs/adr/): decisions and why, in [MADR](https://adr.github.io/madr/) format.
- [`docs/components/`](docs/components/): what each part of jet is for.
- [`docs/reference/`](docs/reference/): exact commands, config keys, variables, output rules and installing.
- [`docs/issues/`](docs/issues/): issues, one Markdown file each.

## Development

```sh
task build                       # build ./jet, versioned from git describe
task dev                         # build and install it as the jet you run (~/.local/bin)
task test                        # unit tests and end-to-end scripts
task test:versions               # the tests against every supported task version
task release:check               # validate the release config and build a snapshot
task lint                        # gofmt check and go vet
UPDATE_GOLDEN=1 task test        # rewrite golden files after an intended change
```

The [reference docs](docs/reference/) are the spec ([ADR 0017](docs/adr/0017-test-with-go-tests-and-testscript.md)):

- Every rule in `docs/reference/` has a test. A feature adds scripts in `cmd/jet/testdata/script/` for the rules it implements; a changed rule changes its script in the same commit.
- A script names the rule it checks in its first comment: `# reference/cli.md: --version prints jet's version.`
- Parsers get table tests; long outputs are golden files checked with `internal/golden`.
- Scripts that need `task` start with `[!exec:task] skip`.
- Scripts that need a terminal use the `pty` command ([pty_test.go](cmd/jet/pty_test.go)): `pty -keys file jet` runs jet with stdin, stdout and stderr on a pseudo-terminal, types the keys, and prints everything it drew and `[exit N]`; with `-screen` it prints only the final screen, and `-delay MS` sets the pause between key lines (default 400).

## Status

Early: every planned issue is done; no release is published yet.
