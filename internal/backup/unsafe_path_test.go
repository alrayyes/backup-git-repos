package backup_test

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type pathLister []string

func (l pathLister) ListRepos(context.Context, backup.State) ([]backup.Repo, error) {
	repos := make([]backup.Repo, 0, len(l))
	for _, path := range l {
		repos = append(repos, backup.Repo{Path: path})
	}

	return repos, nil
}

func TestRunFailsOnlyTheUnsafeRepository(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"", "..", "../x", "team/../../x", "team/./x", "team//x", "/x", `team\..\x`} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			dest := filepath.Join(root, "a", "b", "dest")
			var logs bytes.Buffer
			runner := backup.Runner{Lister: pathLister{path, "team/safe"}, Mirrorer: fakeMirrorer{}, Remoter: fakeRemoter{}}

			res, err := runner.Run(context.Background(), backup.Options{
				Dest: dest, State: backup.StateAll, Log: slog.New(slog.NewTextHandler(&logs, nil)),
			})

			require.NoError(t, err)
			assert.Equal(t, 1, res.Synced)
			assert.Equal(t, 1, res.Failed)
			assert.DirExists(t, filepath.Join(dest, "team", "safe.git"))
			assert.Contains(t, logs.String(), "level=ERROR")
			assert.Contains(t, logs.String(), "unsafe repository path")

			// HEAD is what a sync leaves behind: there must be exactly the safe one.
			var heads []string
			require.NoError(t, filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
				if err == nil && info.Name() == "HEAD" {
					heads = append(heads, p)
				}

				return err
			}))
			assert.Equal(t, []string{filepath.Join(dest, "team", "safe.git", "HEAD")}, heads)
		})
	}
}

// An unsafe path may be a mangled form of a repository that does exist, so
// none of the listing can be trusted to say what has been removed.
func TestRunPrunesNothingWhenAListedPathIsUnsafe(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"", "/team/x", "team//x", "team/./x", `team\x`, "team/x/../x"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			dest, archives := t.TempDir(), t.TempDir()
			mirror := filepath.Join(dest, "team", "x.git")
			archive := filepath.Join(archives, "team", "x.tar.gz")
			require.NoError(t, os.MkdirAll(mirror, 0o755))
			require.NoError(t, os.MkdirAll(filepath.Dir(archive), 0o755))
			require.NoError(t, os.WriteFile(archive, nil, 0o600))
			var logs bytes.Buffer
			runner := backup.Runner{Lister: pathLister{path}, Mirrorer: fakeMirrorer{}, Remoter: fakeRemoter{}}

			res, err := runner.Run(context.Background(), backup.Options{
				Dest: dest, ArchiveDir: archives, State: backup.StateAll, PruneRemoved: true,
				Log: slog.New(slog.NewTextHandler(&logs, nil)),
			})

			require.NoError(t, err)
			assert.Zero(t, res.Pruned)
			assert.DirExists(t, mirror)
			assert.FileExists(t, archive)
			assert.Contains(t, logs.String(), "not pruning")
		})
	}
}

// stateLister returns an unsafe path only in the full listing, which is the
// one a run scoped to a state judges stale mirrors against.
type stateLister struct{}

func (stateLister) ListRepos(_ context.Context, state backup.State) ([]backup.Repo, error) {
	if state == backup.StateAll {
		return []backup.Repo{{Path: "team//x"}}, nil
	}

	return nil, nil
}

func TestRunPrunesNothingWhenOnlyTheFullListingIsUnsafe(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	mirror := filepath.Join(dest, "team", "x.git")
	require.NoError(t, os.MkdirAll(mirror, 0o755))
	runner := backup.Runner{Lister: stateLister{}, Mirrorer: fakeMirrorer{}, Remoter: fakeRemoter{}}

	res, err := runner.Run(context.Background(), backup.Options{Dest: dest, State: backup.StateActive, PruneRemoved: true})

	require.NoError(t, err)
	assert.Zero(t, res.Pruned)
	assert.DirExists(t, mirror)
}
