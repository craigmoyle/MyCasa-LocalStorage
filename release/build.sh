#!/usr/bin/env bash
# Build linux-amd64-casaos-local-storage-<version>.tar.gz with the same layout as upstream's release asset.
#
# Use GNU tar (Linux). Reference run (what CI does, too):
#   docker run --rm --platform linux/amd64 -v "$PWD":/src -w /src golang:1 release/build.sh
#
# Env (all optional):
#   GO_VERSION   Go toolchain to build with, default go1.26.12 (downloaded if the local go differs;
#                the golang image sets GOTOOLCHAIN=local, which is why this is overridden here)
#   COMMIT/DATE  baked into main.commit/main.date; default: git HEAD and its commit date
#
# Notes:
# - CGO is not needed (pure-Go sqlite, fuse and udev); the binary is static, like upstream's goreleaser build.
# - upstream also UPX-compresses the binary; that is skipped here (optional, only saves size).
# - No OAuth client IDs/secrets are baked in (upstream's local-storage build has none either).
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

VERSION=${VERSION:-$(tr -d '[:space:]' <release/VERSION)}
[[ ${VERSION} =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "bad version: ${VERSION}" >&2; exit 1; }
grep -q "Version     = \"${VERSION#v}\"" common/constants.go || { echo "common/constants.go does not match ${VERSION}" >&2; exit 1; }

export GOTOOLCHAIN=${GO_VERSION:-go1.26.12}
export GOFLAGS=-buildvcs=false
COMMIT=${COMMIT:-$(git rev-parse HEAD 2>/dev/null || echo unknown)}
DATE=${DATE:-$(git log -1 --format=%cI 2>/dev/null || echo unknown)}

OUT=release/dist
STAGE=$(mktemp -d)
trap 'rm -rf "${STAGE}"' EXIT
rm -rf "${OUT}"
mkdir -p "${OUT}"

# codegen/ is not committed: API server types from api/local_storage/openapi.yaml and the message bus client
# from the pinned release/message_bus.openapi.yaml.
go generate .

mkdir -p "${STAGE}"
cp -a build "${STAGE}/build"
mkdir -p "${STAGE}/build/sysroot/usr/bin"

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
	-tags musl,netgo,osusergo \
	-ldflags "-X main.commit=${COMMIT} -X main.date=${DATE} -s -w -extldflags '-static'" \
	-o "${STAGE}/build/sysroot/usr/bin/casaos-local-storage" .

NAME=linux-amd64-casaos-local-storage-${VERSION}.tar.gz
(
	cd "${STAGE}"
	# files and symlinks only (no directory entries), like upstream's archive
	find build \( -type f -o -type l \) | LC_ALL=C sort |
		tar --no-recursion --owner=0 --group=0 --numeric-owner --mtime='2000-01-01 00:00:00Z' -czf - -T -
) >"${OUT}/${NAME}"

(cd "${OUT}" && sha256sum "${NAME}" >"${NAME}.sha256")
go version -m "${STAGE}/build/sysroot/usr/bin/casaos-local-storage" | sed -n 1p
ls -l "${OUT}"
cat "${OUT}/${NAME}.sha256"
