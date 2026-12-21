// Package main: Interactive edge-cache endpoint. Requests go through the shared cache.Service
// instance so hits, misses, evictions, and in-flight fetches persist across calls.
//
// Interview map: look for comments identifying the HTTP contract, Go language
// features, concurrency decisions, error handling, and test assertions.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/patrick8bits/stuffAndThings/internal/cache"
)

// newCacheHandler demonstrates dependency injection and closures: it accepts
// a service pointer and returns a handler function capturing that service
// and a per-handler request limiter.
func newCacheHandler(service *cache.Service) http.HandlerFunc {
	// Limit the number of simultaneous API requests.
	// A buffered channel with capacity 8 acts as a counting semaphore. Each
	// active request occupies one slot; this bounds concurrent origin work.
	slots := make(chan struct{}, 8)

	return func(w http.ResponseWriter, r *http.Request) {
		// Method guard enforces the public API contract before parsing or
		// performing work. HTTP 405 and Allow help clients correct their requests.
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed",
				http.StatusMethodNotAllowed)
			return
		}

		// The content key identifies a simulated video object. This is not a filesystem
		// path; a strict allowlist keeps the demonstration intentionally bounded.
		key := r.URL.Query().Get("key")

		// Only permit our five predefined demo objects.
		switch key {
		case "/video/a", "/video/b", "/video/c",
			"/video/d", "/video/e":
			// Valid key.
		default:
			http.Error(w, "Invalid content key",
				http.StatusBadRequest)
			return
		}

		// A nonblocking select acquires a slot, or takes default immediately if
		// all slots are busy. defer releases the slot even on later errors.
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Cache demo busy",
				http.StatusServiceUnavailable)
			return
		}

		// Context carries cancellation and a 2-second deadline into Fetch.
		// A disconnected client can cancel work through r.Context().
		ctx, cancel := context.WithTimeout(
			r.Context(),
			2*time.Second,
		)
		defer cancel()

		// Fetch implements the cache-aside policy and request coalescing; the HTTP
		// handler need not manage cache locks or track in-flight requests itself.
		result, err := service.Fetch(ctx, key)

		if err != nil {
			// An origin-related failure maps to 502, while deadline exhaustion maps to
			// 504. The response intentionally avoids exposing internal error details.
			status := http.StatusBadGateway

			if errors.Is(err, context.DeadlineExceeded) {
				status = http.StatusGatewayTimeout
			}

			http.Error(w, "Cache fetch failed", status)
			return
		}

		// Anonymous struct creates a small endpoint-specific JSON shape: {result,stats}.
		// The statistics represent a snapshot after Fetch, not a transactionally atomic
		// pair with its result if other requests run concurrently.
		response := struct {
			Result cache.FetchResult `json:"result"`
			Stats  cache.Stats       `json:"stats"`
		}{
			Result: result,
			Stats:  service.Snapshot(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")

		// Encoding and writing may fail if the client disconnects. Logging the error
		// helps diagnose response failures without crashing the whole server.
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Cache response encoding failed: %v", err)
		}
	}
}
