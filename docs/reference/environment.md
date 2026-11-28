# Environment reference

| Variable | Does | Default |
| --- | --- | --- |
| `JET_WINDOW_LINES` | Output lines shown in a task's window. | `10` |
| `JET_PLAIN` | `1` acts like `--plain`. | unset |
| `NO_COLOR` | Disables colors; the window still runs. | unset |

Variables go-task reads (such as `TASK_TEMP_DIR`) keep working.

## Set by jet

While drawing windows:

| Variable | Value |
| --- | --- |
| `JET` | `1`, so commands can tell they run under jet. |

That is all: go-task's own settings go to the top-level `task` as flags (`--interactive --output prefixed --verbose`), not as environment variables, so commands see what they see under plain `task` ([ADR 0020](../adr/0020-pass-task-settings-as-flags.md)). Your own `TASK_` variables are passed on unchanged. In plain mode jet sets nothing.
