#!/bin/sh
set -eu
out=${1:?usage: sh build.sh OUTPUT_DIRECTORY}
mkdir -p "$out"
for platform in darwin-arm64 linux-amd64; do
  CGO_ENABLED=0 GOOS=${platform%-*} GOARCH=${platform#*-} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$out/ph-$platform" .
done
cd "$out"
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum ph-darwin-arm64 ph-linux-amd64 > SHA256SUMS
else
  shasum -a 256 ph-darwin-arm64 ph-linux-amd64 > SHA256SUMS
fi
cat SHA256SUMS
