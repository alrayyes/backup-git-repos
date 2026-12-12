package httpauth_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/alrayyes/backup-git-repos/internal/httpauth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const header = "Private-Token"

// recorder answers every request, remembering the token each one carried.
func recorder(t *testing.T, seen *[]string, redirect func(*http.Request) string) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r.Header.Get(header))
		if to := redirect(r); to != "" {
			http.Redirect(w, r, to, http.StatusFound)
		}
	}))
	t.Cleanup(s.Close)

	return s
}

func stay(*http.Request) string { return "" }

func get(t *testing.T, client *http.Client, base, target string) error {
	t.Helper()
	b, err := url.Parse(base)
	require.NoError(t, err)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	require.NoError(t, err)

	resp, err := httpauth.DoSameOrigin(client, req, b, header, "secret")
	if err != nil {
		return fmt.Errorf("get %s: %w", target, err)
	}
	_ = resp.Body.Close()

	return nil
}

func TestDoSameOriginSendsTokenToConfiguredServer(t *testing.T) {
	t.Parallel()

	var seen []string
	own := recorder(t, &seen, stay)

	require.NoError(t, get(t, http.DefaultClient, own.URL+"/forge", own.URL+"/asset"))
	assert.Equal(t, []string{"secret"}, seen)
}

func TestDoSameOriginWithholdsTokenFromOtherHost(t *testing.T) {
	t.Parallel()

	var seen []string
	other := recorder(t, &seen, stay)

	require.NoError(t, get(t, http.DefaultClient, "https://git.example.com", other.URL))
	assert.Equal(t, []string{""}, seen)
}

func TestDoSameOriginDropsTokenOnRedirectAway(t *testing.T) {
	t.Parallel()

	var mine, theirs []string
	other := recorder(t, &theirs, stay)
	own := recorder(t, &mine, func(*http.Request) string { return other.URL })

	require.NoError(t, get(t, http.DefaultClient, own.URL, own.URL+"/asset"))
	assert.Equal(t, []string{"secret"}, mine)
	assert.Equal(t, []string{""}, theirs)
}

func TestDoSameOriginKeepsRedirectLimit(t *testing.T) {
	t.Parallel()

	var seen []string
	own := recorder(t, &seen, func(*http.Request) string { return "/again" })

	require.ErrorContains(t, get(t, http.DefaultClient, own.URL, own.URL), "stopped after 10 redirects")
}

func TestSameOrigin(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		base, target string
		want         bool
	}{
		"same":             {"https://git.example.com/forge", "https://git.example.com/x", true},
		"host case":        {"https://Git.example.com", "https://git.example.com", true},
		"default port":     {"https://git.example.com", "https://git.example.com:443/x", true},
		"other port":       {"https://git.example.com", "https://git.example.com:8443", false},
		"downgrade":        {"https://git.example.com", "http://git.example.com", false},
		"subdomain":        {"https://example.com", "https://assets.example.com", false},
		"suffix lookalike": {"https://example.com", "https://example.com.evil.test", false},
		"userinfo trick":   {"https://example.com", "https://example.com@evil.test", false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			base, err := url.Parse(tc.base)
			require.NoError(t, err)
			target, err := url.Parse(tc.target)
			require.NoError(t, err)

			assert.Equal(t, tc.want, httpauth.SameOrigin(base, target))
		})
	}
}
