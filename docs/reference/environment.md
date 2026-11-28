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
| `TASK_OUTPUT` | `prefixed`, so every task, nested ones too, tags its lines. |
| `TASK_VERBOSE` | `true`, so every task reports start, finish and failure. |
| `FORCE_COLOR`, `CLICOLOR_FORCE` | `1`, for tools that keep colors when writing to a pipe. |

These are set on the `task` process and inherited by everything it runs. In plain mode jet sets none of them.
