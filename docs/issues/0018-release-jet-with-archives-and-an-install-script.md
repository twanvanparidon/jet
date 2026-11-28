---
id: 18
title: Release jet with archives and an install script
kind: feature
status: done
created: 2026-11-28
labels: [build]
---

## Problem
jet can only be built from source; there is no release to download or script to install it.

## Proposal
Pushing a `v*` tag runs the tests and publishes a GitHub release with archives for macOS and Linux (amd64, arm64) and checksums. An `install.sh` downloads the right archive, checks its checksum and installs `jet` into `~/.local/bin`.

## Done when
- [x] A `v*` tag publishes a release with four archives and `checksums.txt` (checked with a snapshot build; the first real tag will confirm it on GitHub).
- [x] The release only publishes after lint and the full test suite pass.
- [x] `install.sh` installs the latest or a given version, verifies the checksum and warns when the install dir is not on `PATH` or `task` is missing.
- [x] `install.sh` is tested against a local release.

## Comments

### 2026-11-28, Claude
[.goreleaser.yaml](../../.goreleaser.yaml) builds static (`CGO_ENABLED=0`) binaries for darwin and linux, amd64 and arm64; [release.yml](../../.github/workflows/release.yml) runs on `v*` tags, installs task 3.53.1, runs `task lint` and `task test`, then GoReleaser. [install.sh](../../install.sh) finds the latest tag through the `/releases/latest` redirect instead of the API, verifies the SHA-256 and installs into `~/.local/bin`.

Checked locally: `goreleaser check` passes, a snapshot build produced all four archives, and `install.sh` installed the real darwin/arm64 snapshot archive from a `file://` release layout. [install_test.go](../../internal/installsh/install_test.go) runs `install.sh` against a fake GitHub release server: latest and pinned versions, the PATH and task warnings, a bad checksum, a missing checksum entry and an unknown version. Usage and releasing are in [reference/install.md](../reference/install.md).

Not checked: the workflow itself has not run on GitHub yet.

### 2026-11-28, Claude
Done in e4356b1, merged into `main`. The release workflow runs for the first time on the first `v*` tag.
