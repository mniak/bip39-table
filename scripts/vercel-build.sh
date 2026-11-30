#!/bin/sh
set -eu

# Use the same Hugo version as the GitHub Pages build, independent of the
# version (if any) installed in the Vercel build image.
HUGO_VERSION=0.170.1
case "$(uname -m)" in
  x86_64) hugo_arch=amd64 ;;
  aarch64 | arm64) hugo_arch=arm64 ;;
  *) echo "Unsupported Hugo build architecture: $(uname -m)" >&2; exit 1 ;;
esac

hugo_dir=$(mktemp -d)
trap 'rm -rf "$hugo_dir"' EXIT
curl -fsSL "https://github.com/gohugoio/hugo/releases/download/v${HUGO_VERSION}/hugo_${HUGO_VERSION}_linux-${hugo_arch}.tar.gz" -o "$hugo_dir/hugo.tar.gz"
tar -xzf "$hugo_dir/hugo.tar.gz" -C "$hugo_dir" hugo
export PATH="$hugo_dir:$PATH"

go run .
