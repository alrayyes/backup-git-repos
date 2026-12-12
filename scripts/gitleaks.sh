#!/bin/sh
# Runs gitleaks from the image docker/gitleaks/Dockerfile pins.
set -eu
top=$(git rev-parse --show-toplevel)
image=$(sed -n 's/^FROM //p' "$top/docker/gitleaks/Dockerfile")

# A linked worktree keeps its git data outside the tree, and a commit hook names
# its own index, so both go in at the paths they have here.
common=$(cd "$(git rev-parse --git-common-dir)" && pwd -P)
set -- "$image" "$@"
for var in GIT_DIR GIT_INDEX_FILE; do
  if printenv "$var" >/dev/null; then
    set -- -e "$var" "$@"
  fi
done
exec "$top/.ci/fail-on-git-error" docker run --rm --network=none \
  --user "$(id -u):$(id -g)" \
  -v "$top:$top" -v "$common:$common" -w "$top" "$@"
