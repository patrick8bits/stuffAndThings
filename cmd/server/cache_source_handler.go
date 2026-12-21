// Package main: Read-only endpoint exposing a fixed set of embedded cache implementation files.
//
// Interview map: look for comments identifying the HTTP contract, Go language
// features, concurrency decisions, error handling, and test assertions.
package main

import (
	"net/http"

	"github.com/patrick8bits/stuffAndThings/internal/cache"
)

// cacheSourceHandler serves an allowlisted Go source file as plain text.
// A fixed selector is passed to the internal package rather than treated as a disk path;
// this prevents arbitrary user-controlled file reads.
func cacheSourceHandler(w http.ResponseWriter, r *http.Request) {
	// Only GET is supported. The Allow header advertises the supported method;
	// HTTP 405 rejects all other verbs before any lookup.
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	// URL.Query().Get reads the optional component query parameter. Missing or
	// unknown selectors are rejected by the Source lookup with HTTP 404.
	component := r.URL.Query().Get("component")

	// Source returns (text, found), a common Go multiple-return idiom.
	// A false result becomes 404 Not Found, not a server crash.
	source, found := cache.Source(component)

	// The public source browser is restricted to a small allowlist exposed
	// by the corresponding internal package.
	if !found {
		http.Error(
			w,
			"Unknown cache component",
			http.StatusNotFound,
		)
		return
	}

	// Use text/plain: the frontend renders source as text, not executable HTML.
	// No-store avoids browser/proxy caching while the demo code is being updated.
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	// Writing a response body returns a byte count and an error. The existing
	// implementation deliberately discards both; client disconnects are not retried.
	_, _ = w.Write([]byte(source))
}
