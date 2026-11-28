# jet

jet runs your [go-task](https://taskfile.dev) Taskfiles with a [gum](https://github.com/charmbracelet/gum)-style interface, so the Taskfiles themselves never depend on gum.

```sh
jet                 # pick a task from an interactive menu
jet cluster:init    # run a task, each task in a live output window
jet --watch flux:sync
```

jet wraps the `task` binary. Plain `task` keeps working on the same Taskfiles with plain output, which is what CI and AI agents need.

## What it does

- Needs only `task`; gum is gone.
- Replaces the `default` picker task and `run.sh` wrappers with built-in UI.
- Styles plain `echo "info: ..."` lines from tasks.
- Asks for missing required vars through go-task's own `--interactive`.
- Shows tasks that have a `desc`, stepped by category once there are many.
- Scaffolds Taskfiles with `jet init` and `jet add <category>`.

## Docs

- [`docs/adr/`](docs/adr/): decisions and why, in [MADR](https://adr.github.io/madr/) format.
- [`docs/components/`](docs/components/): what each part of jet is for.
- [`docs/reference/`](docs/reference/): exact commands, config keys, variables and output rules.
- [`docs/issues/`](docs/issues/): issues, one Markdown file each.

## Status

Design stage; nothing is implemented yet.
