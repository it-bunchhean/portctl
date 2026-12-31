#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist"

if [[ -n "${VERSION:-}" ]]; then
  RELEASE_VERSION="$VERSION"
else
  RELEASE_VERSION="$(git -C "$ROOT" describe --tags --exact-match 2>/dev/null || git -C "$ROOT" describe --tags --always --dirty)"
fi

mkdir -p "$DIST"
rm -f "$DIST"/portctl_linux_*.tar.gz "$DIST/checksums.txt"

for ARCH in amd64 arm64; do
  STAGE="$(mktemp -d)"
  mkdir -p "$STAGE/package"

  CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" \
    go build -trimpath \
    -ldflags "-s -w -X github.com/it-bunchhean/portctl/cmd.version=$RELEASE_VERSION" \
    -o "$STAGE/package/portctl" "$ROOT"

  cp "$ROOT/LICENSE" "$ROOT/README.md" "$STAGE/package/"
  (
    cd "$STAGE"
    tar -czf "$DIST/portctl_linux_${ARCH}.tar.gz" -C package .
  )
  rm -rf "$STAGE"
done

(
  cd "$DIST"
  sha256sum portctl_linux_amd64.tar.gz portctl_linux_arm64.tar.gz > checksums.txt
)

echo "Built $DIST/portctl_linux_amd64.tar.gz"
echo "Built $DIST/portctl_linux_arm64.tar.gz"
echo "Wrote $DIST/checksums.txt"
