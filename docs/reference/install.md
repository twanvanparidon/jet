# Install reference

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/twanvanparidon/jet/main/install.sh | sh
```

jet needs [go-task](https://taskfile.dev/installation) 3.45 or newer on `PATH` ([task versions](cli.md#task-versions)).

`install.sh`:

- Picks the archive for your system: macOS or Linux, amd64 or arm64.
- Installs the latest release, found through GitHub's `/releases/latest` redirect, so no API token or rate limit applies.
- Checks the archive against `checksums.txt` and stops on a mismatch, before installing anything.
- Warns when the install directory is not on `PATH`, or when `task` is missing.
- Needs `curl` or `wget`, `tar`, and `sha256sum` or `shasum`.

| Variable | Does | Default |
| --- | --- | --- |
| `JET_VERSION` | Version to install, with or without `v`. | latest release |
| `JET_INSTALL_DIR` | Directory for the `jet` binary. | `~/.local/bin` |
| `JET_RELEASE_URL` | Base URL of the releases; for tests and mirrors. | `https://github.com/twanvanparidon/jet/releases` |

```sh
curl -fsSL https://raw.githubusercontent.com/twanvanparidon/jet/main/install.sh | JET_VERSION=v0.1.0 sh
```

From source: `go install github.com/twanvanparidon/jet/cmd/jet@latest`.

## Release

Push a `v*` tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

[`release.yml`](../../.github/workflows/release.yml) runs `task lint` and `task test` with task 3.53.1, then GoReleaser ([`.goreleaser.yaml`](../../.goreleaser.yaml)) publishes the GitHub release:

| File | Contents |
| --- | --- |
| `jet_<version>_<os>_<arch>.tar.gz` | `jet`, `LICENSE`, `README.md`; for `darwin` and `linux`, `amd64` and `arm64` |
| `checksums.txt` | SHA-256 of every archive |

The changelog groups `feat` and `fix` commits; `docs`, `test` and merge commits are left out.

`task release:check` validates the config and builds a snapshot into `dist/` without publishing.

Windows is not built: the pseudo-terminal needs ConPTY support first ([ADR 0013](../adr/0013-run-task-in-a-pseudo-terminal.md)).
