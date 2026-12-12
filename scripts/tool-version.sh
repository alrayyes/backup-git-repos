#!/bin/sh
# Prints the version tag of a tool's pinned image, for the actions that take a
# version rather than an image. Usage: tool-version.sh goreleaser
set -eu
sed -n 's/^FROM [^:]*:\(v[0-9.]*\).*/\1/p' "$(dirname "$0")/../docker/$1/Dockerfile" | grep .
