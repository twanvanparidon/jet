# Scaffold

Scaffold creates the Taskfile layout jet expects, so projects start the same way ([ADR 0008](../adr/0008-scaffold-empty-taskfiles.md)).

## Serves

- `jet init`: writes a minimal root `Taskfile.yml` with an empty `includes` block.
- `jet add <category>`: writes a blank `.taskfiles/<category>.yml` and adds it to the root `includes` with `dir: .`.

Scaffold never overwrites an existing file. `jet add` edits the root Taskfile as text, inserting only the new include after the last one, so comments, blank lines and quoting stay as written.
