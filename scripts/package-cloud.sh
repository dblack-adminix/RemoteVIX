#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
mkdir -p release
out="$(pwd)/release"
stage="$(mktemp -d)"
trap 'rm -r -- "$stage"' EXIT
root="$stage/RemoteVIX-Cloud-Linux"
mkdir "$root"
for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -buildvcs=false -trimpath -ldflags '-s -w' \
        -o "$root/remotevix-cloud-linux-$arch" ./cmd/remotevix-cloud
done
install -m 0644 deploy/linux/remotevix-cloud.service deploy/linux/README.md "$root/"
(
    cd "$root"
    sha256sum README.md remotevix-cloud.service remotevix-cloud-linux-amd64 remotevix-cloud-linux-arm64 > SHA256SUMS
)
tar -C "$stage" -czf "$out/RemoteVIX-Cloud-Linux.tar.gz" RemoteVIX-Cloud-Linux
(cd "$out" && sha256sum RemoteVIX-Cloud-Linux.tar.gz > RemoteVIX-Cloud-Linux.tar.gz.sha256)

