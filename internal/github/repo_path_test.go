package github_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestExportersEscapeRepositoryPath(t *testing.T) {
	t.Parallel()

	var requested []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = append(requested, r.URL.EscapedPath())
		body := "[]"
		for suffix, item := range map[string]string{"/issues": `[{"number":1}]`, "/pulls": `[{"number":1}]`} {
			if strings.HasSuffix(r.URL.Path, suffix) {
				body = item
			}
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client, err := github.New(server.URL, "token")
	require.NoError(t, err)

	for _, exp := range []backup.MetadataExporter{
		github.NewIssueExporter(client),
		github.NewPullRequestExporter(client),
		github.NewReleaseExporter(client),
	} {
		require.NoError(t, exp.Export(context.Background(), backup.Repo{Path: ".."}, t.TempDir()))
	}

	assert.Equal(t, []string{
		"/repos/%2E%2E/issues",
		"/repos/%2E%2E/issues/1/comments",
		"/repos/%2E%2E/pulls",
		"/repos/%2E%2E/pulls/1/comments",
		"/repos/%2E%2E/releases",
	}, requested)
}
