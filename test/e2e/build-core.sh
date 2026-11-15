#!/usr/bin/env bash
# Builds the free5gc-core test image from a free5gc checkout (with NF submodules).
# Usage: test/e2e/build-core.sh /path/to/free5gc [image]
set -euo pipefail

FREE5GC_DIR=$(cd "${1:?usage: build-core.sh <free5gc dir> [image]}" && pwd)
IMAGE=${2:-free5gc-core:e2e}
NFS="nrf amf smf udr pcf udm nssf ausf chf nef bsf"
HERE=$(cd "$(dirname "$0")" && pwd)
CTX=$(mktemp -d)
trap 'rm -rf "$CTX"' EXIT

mkdir -p "$CTX/bin"
docker run --rm -v "$FREE5GC_DIR/NFs:/nfs:ro" -v "$CTX/bin:/out" \
  -e CGO_ENABLED=0 -e GOFLAGS=-buildvcs=false golang:1.26.11-alpine \
  sh -c "for nf in $NFS; do cd /nfs/\$nf && go build -o /out/\$nf ./cmd || exit 1; done; chown -R $(id -u):$(id -g) /out"

cp -r "$FREE5GC_DIR/config" "$FREE5GC_DIR/cert" "$CTX/"
cp "$HERE/start-core.sh" "$HERE/core.Dockerfile" "$CTX/"
docker build -t "$IMAGE" -f "$CTX/core.Dockerfile" "$CTX"
echo "built $IMAGE from $(git -C "$FREE5GC_DIR" describe --tags 2>/dev/null || echo "$FREE5GC_DIR")"
