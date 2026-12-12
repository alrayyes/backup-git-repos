#!/usr/bin/env bash
# Tests for dependabot-rebase.sh against a fake gh: which pull requests get a
# rebase comment.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
fails=0

# 1 is behind and unasked. 2 is up to date. 3 is behind but already asked since
# its head was committed. 4 is behind and was only asked before its head. 5 is
# behind and was only "asked" by a stranger.
cat >"$tmp/prs.json" <<'JSON'
[
 {"number":1,"headRefOid":"behind1","commits":[{"committedDate":"2026-01-02T00:00:00Z"}],"comments":[]},
 {"number":2,"headRefOid":"current","commits":[{"committedDate":"2026-01-02T00:00:00Z"}],"comments":[]},
 {"number":3,"headRefOid":"behind3","commits":[{"committedDate":"2026-01-02T00:00:00Z"}],"comments":[{"body":"@dependabot rebase","createdAt":"2026-01-03T00:00:00Z","authorAssociation":"OWNER"}]},
 {"number":4,"headRefOid":"behind4","commits":[{"committedDate":"2026-01-02T00:00:00Z"}],"comments":[{"body":"@dependabot rebase","createdAt":"2026-01-01T00:00:00Z","authorAssociation":"OWNER"}]},
 {"number":5,"headRefOid":"behind5","commits":[{"committedDate":"2026-01-02T00:00:00Z"}],"comments":[{"body":"@dependabot rebase","createdAt":"2026-01-03T00:00:00Z","authorAssociation":"NONE"}]}
]
JSON
cat >"$tmp/gh" <<EOF2
#!/usr/bin/env bash
case "\$1 \$2" in
  # GitHub refuses a bigger query once it has to page every commit's authors.
  "pr list") [[ " \$* " == *" --limit 30 "* ]] || exit 1; cat "$tmp/prs.json" ;;
  "pr comment") echo "\$3" >>"$tmp/commented" ;;
  api\ *) case "\$2" in *current) echo 0 ;; *) echo 1 ;; esac ;;
  *) exit 1 ;;
esac
EOF2
chmod +x "$tmp/gh"

PATH="$tmp:$PATH" GITHUB_REPOSITORY=o/r "$here/dependabot-rebase.sh" >/dev/null
got="$(tr '\n' ' ' <"$tmp/commented")"
if [ "$got" != "1 4 5 " ]; then echo "FAIL commented on '$got', want '1 4 5 '" >&2; fails=$((fails + 1)); fi

[ "$fails" = 0 ] && echo ok
