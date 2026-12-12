package forgejo_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/alrayyes/backup-git-repos/internal/forgejo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReleaseExporterKeepsTokenFromRedirects(t *testing.T) {
	t.Parallel()

	var leaked []string
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		leaked = append(leaked, r.Header.Get("Authorization"))
	}))
	t.Cleanup(other.Close)

	own := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases"):
			_, _ = fmt.Fprint(w, `[{"tag_name":"v1","assets":[{"name":"a","browser_download_url":"http://x/attachments/1"}]}]`)
		case r.URL.Path == "/attachments/1":
			http.Redirect(w, r, other.URL, http.StatusFound)
		}
	}))
	t.Cleanup(own.Close)

	client, err := forgejo.New(own.URL, "secret")
	require.NoError(t, err)

	err = forgejo.NewReleaseExporter(client).Export(context.Background(), backup.Repo{Path: "team/repo"}, t.TempDir())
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

	client, err := forgejo.New(own.URL, "secret")
	require.NoError(t, err)

	// The empty answer may or may not parse; only what was sent matters.
	_, _ = client.ListRepos(context.Background(), backup.StateAll)

	require.NotEmpty(t, leaked)
	for _, token := range leaked {
		assert.Empty(t, token)
	}
}
