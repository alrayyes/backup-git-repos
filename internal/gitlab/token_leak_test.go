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

func TestReleaseExporterKeepsTokenFromOtherHosts(t *testing.T) {
	t.Parallel()

	var leaked []string
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		leaked = append(leaked, r.Header.Get("Authorization")+r.Header.Get("Private-Token"))
	}))
	t.Cleanup(other.Close)

	own := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/releases") {
			_, _ = fmt.Fprintf(w, `[{"tag_name":"v1","assets":{"links":[{"name":"a","url":%q}]}}]`, other.URL+"/asset")
		}
	}))
	t.Cleanup(own.Close)

	client, err := gitlab.New(own.URL, "secret")
	require.NoError(t, err)

	err = gitlab.NewReleaseExporter(client).Export(context.Background(), backup.Repo{Path: "team/repo"}, t.TempDir())
	require.NoError(t, err)

	assert.Equal(t, []string{""}, leaked)
}

func TestListReposKeepsTokenFromRedirects(t *testing.T) {
	t.Parallel()

	var leaked []string
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		leaked = append(leaked, r.Header.Get("Authorization")+r.Header.Get("Private-Token"))
	}))
	t.Cleanup(other.Close)

	own := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	t.Cleanup(own.Close)

	client, err := gitlab.New(own.URL, "secret")
	require.NoError(t, err)

	// The empty answer may or may not parse; only what was sent matters.
	_, _ = client.ListRepos(context.Background(), backup.StateAll)

	require.NotEmpty(t, leaked)
	for _, token := range leaked {
		assert.Empty(t, token)
	}
}
