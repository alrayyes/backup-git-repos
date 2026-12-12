package backup_test

import (
	"context"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type oneRepoLister string

func (l oneRepoLister) ListRepos(context.Context, backup.State) ([]backup.Repo, error) {
	return []backup.Repo{{Path: string(l)}}, nil
}

func TestRunRejectsUnsafeRepositoryPath(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"", "..", "../x", "team/../../x", "team/./x", "team//x", "/x", `team\..\x`} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			dest := t.TempDir()
			runner := backup.Runner{Lister: oneRepoLister(path), Mirrorer: fakeMirrorer{}, Remoter: fakeRemoter{}}

			res, err := runner.Run(context.Background(), backup.Options{Dest: dest, State: backup.StateAll})

			require.ErrorIs(t, err, backup.ErrUnsafeRepoPath)
			assert.Zero(t, res.Synced)
		})
	}
}
