package backup_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMirrorUpdateUsesTheCurrentAddress(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	old, moved := filepath.Join(root, "old.git"), filepath.Join(root, "moved.git")
	dir := filepath.Join(root, "mirror.git")
	git := func(args ...string) string {
		out, err := exec.CommandContext(context.Background(), "git", args...).CombinedOutput()
		require.NoError(t, err, string(out))

		return string(out)
	}
	git("init", "--bare", "--quiet", old)
	require.NoError(t, backup.Mirror{}.Sync(context.Background(), backup.Remote{CloneURL: old}, dir))
	git("init", "--bare", "--quiet", moved)

	require.NoError(t, backup.Mirror{}.Sync(context.Background(), backup.Remote{CloneURL: moved}, dir))

	assert.Equal(t, moved+"\n", git("-C", dir, "remote", "get-url", "origin"))
}
