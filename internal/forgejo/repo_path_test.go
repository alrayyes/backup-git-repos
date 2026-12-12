package forgejo_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/alrayyes/backup-git-repos/internal/forgejo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoteEscapesRepositoryPath(t *testing.T) {
	t.Parallel()

	client, err := forgejo.New("https://git.example.com/forge", "token")
	require.NoError(t, err)

	tests := map[string]struct{ path, want string }{
		"ordinary":     {"team/repo", "https://git.example.com/forge/team/repo.git"},
		"dot segments": {"../../repo", "https://git.example.com/forge/%2E%2E/%2E%2E/repo.git"},
		"reserved":     {"team/a?b#c", "https://git.example.com/forge/team/a%3Fb%23c.git"},
		"pre-escaped":  {"team/%2e%2e", "https://git.example.com/forge/team/%252e%252e.git"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, client.Remote(backup.Repo{Path: tc.path}).CloneURL)
		})
	}
}

func TestIssueExporterEscapesRepositoryPath(t *testing.T) {
	t.Parallel()

	var requested []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = append(requested, r.URL.EscapedPath())
		if len(requested) == 1 {
			_, _ = w.Write([]byte(`[{"number":1}]`))

			return
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(server.Close)

	client, err := forgejo.New(server.URL+"/forge", "token")
	require.NoError(t, err)

	err = forgejo.NewIssueExporter(client).Export(context.Background(), backup.Repo{Path: "../.."}, t.TempDir())
	require.NoError(t, err)

	assert.Equal(t, []string{
		"/forge/api/v1/repos/%2E%2E/%2E%2E/issues",
		"/forge/api/v1/repos/%2E%2E/%2E%2E/issues/1/comments",
	}, requested)
}

func TestExportersEscapeRepositoryPath(t *testing.T) {
	t.Parallel()

	var requested []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = append(requested, r.URL.EscapedPath())
		body := "[]"
		for suffix, item := range map[string]string{"/issues": `[{"number":1}]`, "/pulls": `[{"number":1}]`, "/reviews": `[{"id":7}]`} {
			if strings.HasSuffix(r.URL.Path, suffix) {
				body = item
			}
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client, err := forgejo.New(server.URL, "token")
	require.NoError(t, err)

	for _, exp := range []backup.MetadataExporter{
		forgejo.NewIssueExporter(client),
		forgejo.NewPullRequestExporter(client),
		forgejo.NewReleaseExporter(client),
	} {
		require.NoError(t, exp.Export(context.Background(), backup.Repo{Path: ".."}, t.TempDir()))
	}

	assert.Equal(t, []string{
		"/api/v1/repos/%2E%2E/issues",
		"/api/v1/repos/%2E%2E/issues/1/comments",
		"/api/v1/repos/%2E%2E/pulls",
		"/api/v1/repos/%2E%2E/pulls/1/reviews",
		"/api/v1/repos/%2E%2E/pulls/1/reviews/7/comments",
		"/api/v1/repos/%2E%2E/releases",
	}, requested)
}
