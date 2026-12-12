package github_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/alrayyes/backup-git-repos/internal/github"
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
			_, _ = fmt.Fprintf(w, `[{"tag_name":"v1","assets":[{"name":"a","url":%q}]}]`, other.URL+"/asset")
		}
	}))
	t.Cleanup(own.Close)

	client, err := github.New(own.URL, "secret")
	require.NoError(t, err)

	err = github.NewReleaseExporter(client).Export(context.Background(), backup.Repo{Path: "team/repo"}, t.TempDir())
	require.NoError(t, err)

	assert.Equal(t, []string{""}, leaked)
}
