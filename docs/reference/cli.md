# CLI reference

## Commands

| Command | Does |
| --- | --- |
| `jet` | Open the picker. |
| `jet <task>... [flags] [VAR=value]...` | Run tasks; same arguments as `task`. |
| `jet -- <task>` | Run a task whose name clashes with a jet command. |
| `jet init` | Write a minimal root `Taskfile.yml`. |
| `jet add <category>` | Write `.taskfiles/<category>.yml` and include it in the root. |

## Flags

All `task` flags pass to `task` unchanged (`--watch`, `--dry`, `--force`, `--yes`, `--list`, ...). jet adds:

| Flag | Does |
| --- | --- |
| `--plain` | Disable the output window and styling. |
| `--all` | Show tasks without a `desc` in the picker. |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success, or the picker was cancelled. |
| `130` | Interrupted with Ctrl+C. |
| other | Passed through from `task`. |
