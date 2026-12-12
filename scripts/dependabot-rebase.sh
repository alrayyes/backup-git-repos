#!/usr/bin/env bash
# Asks Dependabot to rebase each of its open pull requests that is behind main.
# Branch protection requires an up-to-date branch, and Dependabot only rebases
# by itself to resolve a conflict.
#
# One request per head: a pull request already asked since its last commit is
# left alone. GH_TOKEN must belong to a user with push access, since Dependabot
# ignores commands from GITHUB_TOKEN.
set -euo pipefail

repo="${GITHUB_REPOSITORY:?}"
command="@dependabot rebase"

gh pr list --repo "$repo" --base main --author app/dependabot --limit 100 \
  --json number,headRefOid,commits,comments |
  jq -r --arg command "$command" '
    .[]
    | (.commits | last | .committedDate) as $head
    | select([.comments[] | select(.body == $command and .createdAt > $head)] | length == 0)
    | "\(.number) \(.headRefOid)"' |
  while read -r number sha; do
    behind="$(gh api "repos/$repo/compare/main...$sha" --jq .behind_by)"
    [ "$behind" = 0 ] && continue
    gh pr comment "$number" --repo "$repo" --body "$command"
  done
