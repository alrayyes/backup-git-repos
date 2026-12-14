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

// A listed repository is still on the forge, however odd its path, so
// --prune-removed must not treat its mirror as stale.
func TestRunKeepsTheMirrorOfAnUnsafeRepository(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	mirror := filepath.Join(dest, "team", `a\b.git`)
	require.NoError(t, os.MkdirAll(mirror, 0o755))
	runner := backup.Runner{Lister: pathLister{`team/a\b`}, Mirrorer: fakeMirrorer{}, Remoter: fakeRemoter{}}

	res, err := runner.Run(context.Background(), backup.Options{Dest: dest, State: backup.StateAll, PruneRemoved: true})

	require.NoError(t, err)
	assert.Zero(t, res.Pruned)
	assert.DirExists(t, mirror)
}
