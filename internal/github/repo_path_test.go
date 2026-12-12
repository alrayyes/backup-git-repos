package github_test

import (
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/alrayyes/backup-git-repos/internal/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoteEscapesRepositoryPath(t *testing.T) {
	t.Parallel()

	client, err := github.New("", "token")
	require.NoError(t, err)

	got := client.Remote(backup.Repo{Path: "../.."}).CloneURL

	assert.Equal(t, "https://github.com/%2E%2E/...git", got)
}
