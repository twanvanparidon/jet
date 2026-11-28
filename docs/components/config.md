# Config

Config reads jet's one optional file, the user config ([ADR 0005](../adr/0005-optional-user-config.md)).

## Serves

- How jet behaves for one person, such as when the [picker](picker.md) switches to steps.
- Defaults: jet runs the same with no file at all.

Config does not change which tasks exist, run or show; the Taskfile decides that.

File path and key: [reference/config.md](../reference/config.md).
