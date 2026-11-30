#!/bin/sh
set -eu

# The Vercel build image has no Go, so download the version from go.mod.
GO_VERSION=$(awk '$1 == "go" { print $2; exit }' go.mod)
case "$(uname -m)" in
  x86_64) go_arch=amd64 ;;
  aarch64 | arm64) go_arch=arm64 ;;
  *) echo "Unsupported Go build architecture: $(uname -m)" >&2; exit 1 ;;
esac

go_dir=$(mktemp -d)
trap 'rm -rf "$go_dir"' EXIT
curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${go_arch}.tar.gz" | tar -xz -C "$go_dir"
export PATH="$go_dir/go/bin:$PATH"
export GOTOOLCHAIN=local

go run .
