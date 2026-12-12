package backup_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/backup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMirrorDoesNotFollowRedirects(t *testing.T) {
	t.Parallel()

	var followed atomic.Int64
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		followed.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(other.Close)

	own := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+r.URL.RequestURI(), http.StatusFound)
	}))
	t.Cleanup(own.Close)

	remote := backup.Remote{CloneURL: own.URL + "/team/repo.git", AuthHeader: "Basic secret"}

	require.Error(t, backup.Mirror{}.Sync(context.Background(), remote, filepath.Join(t.TempDir(), "repo.git")))
	assert.Zero(t, followed.Load())
}
