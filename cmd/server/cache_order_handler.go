// Package main: Read-only cache-order endpoint. It returns keys ordered least-recently-used
// to most-recently-used for the animated browser visualization.
//
// Interview map: look for comments identifying the HTTP contract, Go language
// features, concurrency decisions, error handling, and test assertions.
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/patrick8bits/stuffAndThings/internal/cache"
)

// newCacheOrderHandler returns GET /api/cache/order. It exposes keys, not
// contents, and keeps recency bookkeeping inside the cache package.
func newCacheOrderHandler(service *cache.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Method guard enforces the public API contract before parsing or
		// performing work. HTTP 405 and Allow help clients correct their requests.
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		// The JSON field "order" is a slice ordered LRU -> MRU. The first element
		// is the next eviction candidate; the last was touched most recently.
		response := struct {
			Order []string `json:"order"`
		}{
			// KeysLRU returns a safe copy of the ordering; callers cannot mutate the
			// internal linked list by editing the returned slice.
			Order: service.KeysLRU(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")

		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Cache order encoding failed: %v", err)
		}
	}
}
