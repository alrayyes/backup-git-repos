package urlpath_test

import (
	"net/url"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/urlpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEscape(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ in, want string }{
		"ordinary":     {"team/repo.git", "team/repo.git"},
		"dot segments": {"../x/./..", "%2E%2E/x/%2E/%2E%2E"},
		"reserved":     {"team/a?b#c d", "team/a%3Fb%23c%20d"},
		"pre-escaped":  {"team/%2e%2e", "team/%252e%252e"},
		"leading dot":  {"team/.github", "team/.github"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, urlpath.Escape(tc.in))
		})
	}
}

func TestSegment(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "group%2Fproject", urlpath.Segment("group/project"))
	assert.Equal(t, "%2E%2E", urlpath.Segment(".."))
	assert.Equal(t, "%2E", urlpath.Segment("."))
}

func TestJoin(t *testing.T) {
	t.Parallel()

	base, err := url.Parse("https://example.com/forge")
	require.NoError(t, err)

	got := urlpath.Join(base, "/api/"+urlpath.Segment("..")+"/issues")

	assert.Equal(t, "https://example.com/forge/api/%2E%2E/issues", got.String())
}
