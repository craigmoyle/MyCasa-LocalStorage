# MyCasa-LocalStorage

This is the MyCasa fork of IceWhale's [CasaOS-LocalStorage](https://github.com/IceWhaleTech/CasaOS-LocalStorage). [MyCasa](https://github.com/craigmoyle/MyCasa) is a maintained fork of CasaOS, which is end-of-life upstream. It is not affiliated with or endorsed by IceWhale.

Local storage service provides local storage and disk management to CasaOS: detecting disks, mounting and merging them, and storage settings.

## Version

v0.4.21, based on upstream tag `v0.4.4`. Release: [v0.4.21](https://github.com/craigmoyle/MyCasa-LocalStorage/releases/tag/v0.4.21); asset `linux-amd64-casaos-local-storage-v0.4.21.tar.gz` (with a `.sha256` file next to it). Earlier: v0.4.19 (shell-command hardening).

## What MyCasa changed

- **Request log (v0.4.20).** The request log no longer records the URL query, so a login token passed as `?token=` is not written to the journal.
- Dependencies raised, Go 1.26.12 (Echo 4.16.x with `echo-jwt`, kin-openapi, x/*, grpc, and others). No advisory counts are recorded for this component.
- Unused code removed (unreleased): the cloud-drive backend (`/v1/cloud`, `/v1/driver`, `/v1/recover`, rclone; the gateway already sent those paths to the MyCasa core service) and the migration tool and script for versions before 0.3.7.
- Echo 4.16 no longer reads `X-Forwarded-For` in `RealIP()` unless an extractor is set, so the v2 router sets `e.IPExtractor` (trusting only loopback). Regression tests cover it. The 401 response body of the old JWT middleware is kept.
- Tests that a database made by the old binary opens with the new one (sqlite round trip and legacy DB).
- The message bus spec used for code generation is pinned.
- Reproducible build, release workflow, Dependabot, actions on Node 24. No OAuth credentials are baked in (upstream's build has none either).
- v0.4.19: device paths and mount points from API requests are validated and disk commands run without a shell, so an account token can no longer run commands as root through the format/mount/umount routes. Details in `release/NOTES.md`.

## Build

`release/build.sh` builds `dist/linux-amd64-casaos-local-storage-<version>.tar.gz` and its `.sha256`. It needs Go 1.26.12 and network access (`go generate`, modules). Reproducible run in Docker:

```bash
docker run --rm --platform linux/amd64 -v "$PWD":/src -w /src golang:1 release/build.sh
```

The header of the script lists the options.

## Release

Push a tag `v*` that matches `release/VERSION`. The workflow `.github/workflows/release-craig.yml` builds the tarball and uploads it, with its `.sha256`, to the GitHub release for that tag. Upstream's workflows are disabled (`*.disabled`).

## Install and update

This component is installed as part of the MyCasa release set, not on its own. On an existing CasaOS install:

```bash
curl -fsSLo update.sh https://raw.githubusercontent.com/craigmoyle/MyCasa/main/update.sh
sudo bash update.sh --check
sudo bash update.sh
```

See the [MyCasa README](https://github.com/craigmoyle/MyCasa#readme) for scope, what is tested, rollback, and the other components.
Binaries, services, config paths (`/etc/casaos`, `/var/lib/casaos`), Go module paths and release asset names keep the CasaOS names on purpose, so existing installs and updates keep working.

## Credits and licence

CasaOS was created by IceWhale Technology and its contributors. MyCasa keeps upstream's history and licence: Apache License 2.0, in [LICENSE](LICENSE). Not endorsed by IceWhale. Upstream: <https://github.com/IceWhaleTech/CasaOS-LocalStorage>.
