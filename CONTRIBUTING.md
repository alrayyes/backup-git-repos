# Contributing

How to work on the tool. If you only want to run it, the [README](README.md)
has everything you need and none of this.

The short version: the failing test comes first, the linters run in git hooks
and in CI on the same commands, and every one of them is here for a reason
recorded below.

## What you need

Running the tool needs Go and `git` on `PATH`. Working on it needs:

- **Go 1.26** or newer, to build and run the tool directly on this machine.
- **[bun](https://bun.sh)** for the Node-shaped tooling: commitlint, Biome,
  Biome, markdownlint-cli2 and lefthook. Not npm. The lockfile is
  `bun.lock`.
- **Docker**, for every Go-related hook (`go-mod-fmt`, `go-mod-tidy`,
  `go-test`, `golangci-lint-fmt`/`golangci-lint`), the integration test
  suites (`go test ./...` never touches it; `-tags=integration` does), the
  `docker-build` check, and linting `Dockerfile` with hadolint. None of
  these run against a locally installed `golangci-lint` any more — they
  all run through the pinned images `rules/go.md`/`rules/go-lint.md`
  specify, so the toolchain version a hook runs with is never a question
  this machine's package manager gets a vote on.
- **[Vale](https://vale.sh)** needs nothing installed beyond Docker:
  `scripts/vale.sh` runs it from a
  [container image](https://github.com/alrayyes/vale) that carries the Google and
  proselint packages. `.github/vale/Dockerfile` is the one place the image is
  pinned, and Dependabot bumps it there.
- **[govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)**,
  to check dependencies for known vulnerabilities before pushing one.
- **Tool versions** are each written once. Dependabot bumps the images under
  `docker/`. Three are bumped by hand: `bun` in `.bun-version`, govulncheck in
  `scripts/govulncheck.sh`, and the Go image in `docker/go/Dockerfile`, which
  moves together with `go.mod`.

## Getting set up

```bash
# Install the Go tooling. golangci-lint here is only for editor
# integration and ad hoc runs -- the hooks and CI both use the pinned
# Docker image instead, never this one.
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

# Installs the Node-shaped tooling and the git hooks: lefthook is pinned in
# package.json, and the `prepare` script runs it for you.
bun install

# Run the fast suite
go test ./...

# Run and fix by hand, through the same pinned image the hooks use
bun run golangci-lint -- run
bun run golangci-lint -- fmt

# Check for known vulnerabilities in dependencies
govulncheck ./...

# Test commit message format
echo "feat: add new feature" | bunx commitlint
```

## Tests

Three lanes, because a real GitLab instance is too heavy to boot on every
push.

- `go test ./...` — unit tests and a contract suite run against an in-memory
  fake. No network, no containers. This is what `pre-push` runs.
- `go test -tags=integration -race ./...` — boots a real Forgejo container
  (seconds, via the official `testcontainers-go` module) and exercises the
  full mirror-and-refresh path against it. The GitLab and GitHub halves of
  this lane are served from recorded API fixtures in `testdata/`, not a live
  GitLab or GitHub.com. CI runs this on every pull request.
- `go test -tags='integration gitlab' ./internal/gitlab/...` — boots a real
  GitLab CE container, which wants several minutes and several gigabytes.
  **Not run in CI at all.** A dedicated nightly workflow used to run this on
  a schedule; it was removed after six separate incidents in under a
  month, none of them a real regression in this
  project's own code — a testcontainers race, an async-diff timing quirk, an
  unauthenticated-download edge case, and finally an upstream GitLab CE
  behaviour change the pinned image picked up. A scheduled job nobody's
  watching just accumulates red runs instead of catching anything. Run this
  by hand against a live container whenever you change the GitLab adapter.

GitHub.com has no self-hosted equivalent to boot, so its recorded fixtures in
`internal/github/testdata/` are hand-authored against GitHub's REST API
documentation rather than captured from a live instance the way GitLab's
`-update` flag does. Keep them in sync by hand if that API's response shape
changes.

That gap includes Git LFS. `Mirror.syncLFS` is proven end-to-end against a
real, non-mocked container for both Forgejo and GitLab -- `git lfs fsck`
against the resulting mirror reports no missing objects, for a fresh clone
and for an incremental update alike. `internal/github`'s `Remote()` already
authenticates as HTTP Basic. That's the form GitLab and Forgejo both need
for LFS too, so there's reason to expect it already works against
GitHub.com -- but nobody has actually mirrored an LFS-tracked GitHub
repository and checked.
Treat GitHub's LFS support as expected to work, not verified against a live
server, until something changes that.

The contract suite lives once, in `testing.go`, and runs against the fake,
the Forgejo adapter, the GitLab adapter, and the GitHub adapter alike — the
thing that keeps a handwritten fake honest is a real dependency checked
against the same assertions. When the GitLab fixtures drift from what the
live API actually returns, running the `gitlab`-tagged suite by hand with its
`-update` flag refreshes them and the diff shows what changed.

Acceptance tests keep the specification separate from the driver: what the
tool does, in domain terms, doesn't know whether it's talking to a fake or a
container. Only the driver does.

## Git hooks

This project uses [lefthook](https://github.com/evilmartians/lefthook) to
manage git hooks, pinned in `package.json` like every other tool here, so `bun
install` puts them in place and everyone gets the same version:

- **pre-commit**: scans the index for secrets with `gitleaks`, then fixes staged
  files in place — `golangci-lint fmt` on Go, `biome format --write` then
  `markdownlint-cli2 --fix` on Markdown, `biome --write` on YAML,
  `biome check --write` on JSON, and Vale on Markdown (check only). Every job
  gets only the staged files, so a half-finished file elsewhere in the tree
  can't fail a commit. Nothing builds or fetches here: hadolint,
  `goreleaser check` and the `docker-build` check run in `pre-push` and CI.
  `golangci-lint fmt` needs Docker, same as the integration suites below.
- **commit-msg**: validates commit messages with
  [commitlint](https://commitlint.js.org/) against
  [Conventional Commits](https://www.conventionalcommits.org/). It also rejects
  a `feat:`, `fix:` or `perf:` commit that touches no shipped code
  (`.ci/check-release-type` lists the paths), since those types cut a release.
- **pre-push**: runs `gitleaks` over the whole history, `golangci-lint run`,
  hadolint, `goreleaser check`, the Docker build, `go test -race ./...`,
  `go mod tidy -diff`, `go mod edit -fmt` (all through the pinned Docker images
  `scripts/docker-go.sh`/`scripts/docker-golangci-lint.sh` wrap), then re-checks
  every preceding linter across the whole repository, so nothing reaches the
  remote that CI would reject.

The container suites are the deliberate omission from `pre-push`. A Forgejo
boot is more than a push should wait on, and CI runs it on every pull request
regardless. Run `go test -tags=integration ./...` yourself before pushing a
change to an adapter.

`govulncheck` is the other deliberate omission: it queries the vulnerability
database over the network on every run, the same reason LTeX stays out of the
hooks below. CI runs it on a pull request that touches Go code or `go.mod`,
and fails only on a vulnerability that pull request adds over its base (`bun
audit` does the same for `bun.lock`). `advisory-scan.yml` audits `main` daily
and keeps one open `Dependency advisories` issue for what is already there;
nothing is ignored. Run `govulncheck ./...` yourself before pushing a
dependency change.

Installing and running the `.deb`/`.rpm` it builds is a third.
`goreleaser check` in CI already validates `.goreleaser.yaml` on every push,
but only for syntax: it never builds or installs anything, so a broken
package would still pass it. `packaging.yml` catches that instead, gated to
runs where a pull request touches `.goreleaser.yaml`, since
building every package format on every unrelated change would slow CI down
for no reason. Reproduce it yourself before touching either file:

```bash
# Build the .deb/.rpm without a real release
bun run goreleaser -- release --snapshot --clean --skip=docker,aur

# Check the archive holds the binary, LICENSE, README and a man page
scripts/check-archive.sh dist/backup-git-repos_*_linux_amd64.tar.gz

# Install and run one, the same way CI does, in a real (non-slim) base image
docker run --rm -v "$PWD/dist:/dist:ro" debian:trixie \
  bash -c 'dpkg -i /dist/backup-git-repos_*_linux_amd64.deb && backup-git-repos version'

# Nix
nix flake check && nix build
```

The Nix half has its own workflow, `nix.yml`, and `Nix flake check` is a
required check on `main`. It reports on every pull request and skips itself
unless the change touches `flake.nix`, `flake.lock`, `go.mod` or `go.sum`.
`go.mod` and `go.sum` matter because the flake pins `vendorHash`; on a
Dependabot Go bump `nix-vendorhash.yml` updates it for you.

`govulncheck`, `bun audit` and `Nix flake check` wait for a `changes` job, and
GitHub counts a skipped required check as a success. So when `changes` doesn't
succeed, they run and fail.

Dependabot pull requests merge themselves once the required checks pass. After
each push to `main`, `dependabot-rebase.yml` asks Dependabot to rebase the ones
that fell behind.

Both Dependabot workflows use `pull_request_target`, so `RELEASE_TOKEN` lives
only in the Actions secrets. GitHub only runs that trigger here because an
Actions policy allows it. A change to either workflow takes effect on `main`.

The hooks and the GitHub Actions workflows run the same commands on purpose.
The hook catches a problem early; CI is the gate you can't skip.

## Prose

[Vale](https://vale.sh) checks style: house voice, weasel words, corporate
speak. `scripts/vale.sh` runs it from an image that carries the Google and
proselint packages, so nothing downloads Vale or its styles. The commit hook
lints staged Markdown, `pre-push` the whole tree. CI runs it and only warns,
because a merge blocked by an opinion teaches people to reach for
`--no-verify`.

[ltex-cli-plus](https://github.com/ltex-plus/ltex-ls-plus) checks mechanics:
grammar, spelling, punctuation, by wrapping LanguageTool. This one fails the
build, because mechanics have a right answer. It stays out of the git hooks,
since it's a ~300 MB download shipping its own Java runtime, so run the same
engine in your editor over LSP (`ltex-ls-plus`, or `harper-ls` if you want
something lighter) and let CI be the fallback rather than the first time you
hear about a typo.

`styles/House/` holds the rules no published style guide covers:
`Filler.yml` for vocabulary that says nothing, `EmDash.yml` for a paragraph
leaning on more than one em-dash where a full stop would do.

Project vocabulary lives in two places, one per tool:
`styles/config/vocabularies/House/accept.txt` for Vale, `ltex.dictionary` in
`.ltex.json` for LTeX. Add new jargon, such as a forge name or a flag, to
both. Vale's copy also pins the casing, since `Vale.Terms` is on: spell a
product name any other way and it says so.

## Dead code

[`deadcode`](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode) reports
functions no `main` can reach, including exported ones. Tests don't count as
callers. It's pinned as a tool in `go.mod` and is report-only: CI runs
`.ci/deadcode-report`, which prints what's new and passes either way. It runs
once for each of `linux` and `darwin`, and reports a function only if it's dead
in all of them.

```sh
.ci/deadcode-report        # what's new, report-only
.ci/test-deadcode-report   # the report's own cases
```

`.deadcode-allow` lists the findings to keep quiet about, one `<package>
<function>` per line. Rewrite it with `.ci/deadcode-report --list`, redirected
into the file.

## Commit messages

Commits follow [Conventional Commits](https://www.conventionalcommits.org/),
checked by commitlint on `commit-msg`:

```text
<type>[optional scope]: <description>

Types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert
```

Examples:

```text
feat: list forgejo repos over the api
fix(mirror): keep the token out of .git/config
docs: document restoring from an archive
```

Configuration is in `.commitlintrc.json` and follows
`@commitlint/config-conventional`.

## Releases

[release-please](https://github.com/googleapis/release-please) reads the
Conventional Commits on `main` and keeps a release pull request open with the
next version and changelog. Merging it tags the release, which
[goreleaser](https://goreleaser.com/) then builds and attaches binaries to, as
a second job in the same workflow gated on the tag having just been created.
Nobody picks a version by hand.

That same goreleaser job also builds and pushes a multi-arch (`linux/amd64`,
`linux/arm64`) container image to `ghcr.io/alrayyes/backup-git-repos`, tagged
`latest` and with the version. `Dockerfile` is a plain runtime image, not a
build stage -- goreleaser cross-compiles the binaries first and stages each
platform's into the image build context itself
(`dockers_v2` in `.goreleaser.yaml`).
