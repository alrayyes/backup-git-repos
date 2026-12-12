package gitlab_test

import (
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/alrayyes/backup-git-repos/internal/gitlab"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoteEscapesRepositoryPath(t *testing.T) {
	t.Parallel()

	client, err := gitlab.New("https://gitlab.example.com/sub", "token")
	require.NoError(t, err)

	got := client.Remote(backup.Repo{Path: "../../repo"}).CloneURL

	assert.Equal(t, "https://gitlab.example.com/sub/%2E%2E/%2E%2E/repo.git", got)
}
