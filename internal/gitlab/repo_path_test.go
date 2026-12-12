package gitlab_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestExportersEscapeRepositoryPath(t *testing.T) {
	t.Parallel()

	var requested []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = append(requested, r.URL.EscapedPath())
		body := "[]"
		for suffix, item := range map[string]string{"/issues": `[{"iid":1}]`, "/merge_requests": `[{"iid":1}]`} {
			if strings.HasSuffix(r.URL.Path, suffix) {
				body = item
			}
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client, err := gitlab.New(server.URL, "token")
	require.NoError(t, err)

	for _, exp := range []backup.MetadataExporter{
		gitlab.NewIssueExporter(client),
		gitlab.NewPullRequestExporter(client),
		gitlab.NewReleaseExporter(client),
	} {
		require.NoError(t, exp.Export(context.Background(), backup.Repo{Path: ".."}, t.TempDir()))
	}

	assert.Equal(t, []string{
		"/api/v4/projects/%2E%2E/issues",
		"/api/v4/projects/%2E%2E/issues/1/notes",
		"/api/v4/projects/%2E%2E/merge_requests",
		"/api/v4/projects/%2E%2E/merge_requests/1/discussions",
		"/api/v4/projects/%2E%2E/releases",
	}, requested)
}

func TestReleaseExporterEscapesUploadPath(t *testing.T) {
	t.Parallel()

	var requested []string
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = append(requested, r.URL.EscapedPath())
		if strings.HasSuffix(r.URL.Path, "/releases") {
			link := server.URL + "/group/sub/repo/uploads/deadbeef/a%20100%25.txt"
			_, _ = fmt.Fprintf(w, `[{"tag_name":"v1","assets":{"links":[{"name":"asset","url":%q}]}}]`, link)
		}
	}))
	t.Cleanup(server.Close)

	client, err := gitlab.New(server.URL, "token")
	require.NoError(t, err)

	err = gitlab.NewReleaseExporter(client).Export(context.Background(), backup.Repo{Path: "group/sub/repo"}, t.TempDir())
	require.NoError(t, err)

	assert.Equal(t, []string{
		"/api/v4/projects/group%2Fsub%2Frepo/releases",
		"/api/v4/projects/group%2Fsub%2Frepo/uploads/deadbeef/a%20100%25.txt",
	}, requested)
}
