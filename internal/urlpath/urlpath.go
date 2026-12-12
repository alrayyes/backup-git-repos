// Package urlpath escapes paths a forge's API reported before they reach
// url.JoinPath, which expects escaped elements and resolves dot segments.
// Encoding dots only protects requests Go sends itself: git and curl still
// resolve them, so package backup rejects such repository paths outright.
package urlpath

import (
	"net/url"
	"strings"
)

// Segment escapes s as a single path segment, slashes included. url.PathEscape
// leaves dots alone, so "." and ".." are encoded by hand.
func Segment(s string) string {
	if s == "." || s == ".." {
		return strings.ReplaceAll(s, ".", "%2E")
	}

	return url.PathEscape(s)
}

// Escape escapes each slash-separated segment of p, keeping the slashes.
func Escape(p string) string {
	segments := strings.Split(p, "/")
	for i, s := range segments {
		segments[i] = Segment(s)
	}

	return strings.Join(segments, "/")
}

// Join appends path to base. The caller escapes every server-reported part of
// path with Segment or Escape first.
func Join(base *url.URL, path string) *url.URL {
	// gosec only accepts url.PathEscape written inline, which leaves ".." in
	// place, so this is the one JoinPath call it has to be told about.
	return base.JoinPath(path) //nolint:gosec,nolintlint // G125: callers escape; 2.15 has no G125
}
