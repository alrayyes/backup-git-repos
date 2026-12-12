#!/bin/sh
# Lints the Dockerfile with the image docker/hadolint/Dockerfile pins.
set -eu
cd "$(dirname "$0")/.."
exec docker run --rm --network=none -v "$PWD:/repo:ro" -w /repo \
  "$(sed -n 's/^FROM //p' docker/hadolint/Dockerfile)" hadolint Dockerfile
