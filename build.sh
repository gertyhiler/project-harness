#!/bin/sh
set -eu
out=${1:?usage: sh build.sh OUTPUT_DIRECTORY}
version=$(sed -n 's/^const version = "\(.*\)"$/\1/p' handbook.go)
test -n "$version"
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -f "$tmp/ph"; rmdir "$tmp"' EXIT
export COPYFILE_DISABLE=1
set --
for platform in darwin-arm64 darwin-amd64 linux-arm64 linux-amd64; do
  os=${platform%-*}
  arch=${platform#*-}
  archive="ph_${version}_${os}_${arch}.tar.gz"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$out/ph-$platform" .
  cp "$out/ph-$platform" "$tmp/ph"
  chmod 755 "$tmp/ph"
  TZ=UTC touch -t 200001010000 "$tmp/ph"
  case $(tar --version) in
    *bsdtar*) tar --uid 0 --gid 0 --uname root --gname root -czf "$out/$archive" -C "$tmp" ph ;;
    *) tar --owner=0 --group=0 -czf "$out/$archive" -C "$tmp" ph ;;
  esac
  set -- "$@" "$archive"
done
cd "$out"
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum "$@" > SHA256SUMS
else
  shasum -a 256 "$@" > SHA256SUMS
fi
cat SHA256SUMS
