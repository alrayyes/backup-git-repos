package httpauth

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// maxRedirects matches net/http's own limit, which a custom CheckRedirect
// replaces.
const maxRedirects = 10

var errTooManyRedirects = errors.New("stopped after 10 redirects")

// SameOrigin reports whether target has base's scheme, host and port.
func SameOrigin(base, target *url.URL) bool {
	port := func(u *url.URL) string {
		if p := u.Port(); p != "" {
			return p
		}
		if strings.EqualFold(u.Scheme, "https") {
			return "443"
		}

		return "80"
	}

	return strings.EqualFold(base.Scheme, target.Scheme) &&
		strings.EqualFold(base.Hostname(), target.Hostname()) &&
		port(base) == port(target)
}

// DoSameOrigin sends req, adding the credential header only while the request
// is going to base's own origin. Use it for any address a forge's API chose.
// net/http drops Authorization on some cross-host redirects but keeps it for
// subdomains, and never drops a header like GitLab's PRIVATE-TOKEN.
func DoSameOrigin(client *http.Client, req *http.Request, base *url.URL, header, value string) (*http.Response, error) {
	req.Header.Del(header)
	if SameOrigin(base, req.URL) {
		req.Header.Set(header, value)
	}

	guarded := *client
	guarded.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if !SameOrigin(base, next.URL) {
			next.Header.Del(header)
		}
		if client.CheckRedirect != nil {
			return client.CheckRedirect(next, via)
		}
		if len(via) >= maxRedirects {
			return errTooManyRedirects
		}

		return nil
	}

	// The address is the server's to choose: the token is what is held back.
	resp, err := guarded.Do(req) //nolint:gosec // G704: see above
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}

	return resp, nil
}
