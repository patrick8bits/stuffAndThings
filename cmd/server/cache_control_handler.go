// Package main: Control-plane endpoints for inspecting and resetting the shared demo cache.
// Handlers use a pointer to the same cache.Service as the content endpoint.
//
// Interview map: look for comments identifying the HTTP contract, Go language
// features, concurrency decisions, error handling, and test assertions.
package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/patrick8bits/stuffAndThings/internal/cache"
)

// Encode a consistent statistics response.
// writeCacheStats centralizes the JSON response shape for GET stats and POST
// reset, keeping their output contract consistent.
func writeCacheStats(w http.ResponseWriter, stats cache.Stats) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	// The anonymous wrapper deliberately returns {"stats": ...} rather than a
	// bare stats object, matching the browser JavaScript API contract.
	response := struct {
		Stats cache.Stats `json:"stats"`
	}{
		Stats: stats,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Cache stats encoding failed: %v", err)
	}
}

// GET /api/cache/stats
// newCacheStatsHandler returns a GET handler bound to the shared service.
// The closure retains the service pointer between requests.
func newCacheStatsHandler(service *cache.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed",
				http.StatusMethodNotAllowed)
			return
		}

		// Snapshot provides a threadsafe statistics view without exposing the cache
		// map or doubly linked list to the HTTP layer.
		writeCacheStats(w, service.Snapshot())
	}
}

// POST /api/cache/reset
// newCacheResetHandler uses POST because resetting changes server state;
// GET should be read-only and safe to repeat without side effects.
func newCacheResetHandler(service *cache.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Method not allowed",
				http.StatusMethodNotAllowed)
			return
		}

		// A reset is rejected while a shared origin fetch is in flight to avoid
		// invalidating state mid-operation. errors.Is compares wrapped sentinel errors.
		if err := service.Reset(); err != nil {
			// HTTP 409 Conflict communicates "request valid, but incompatible with
			// current state" rather than treating an active fetch as a server crash.
			if errors.Is(err, cache.ErrResetBusy) {
				http.Error(w, "Cache is busy",
					http.StatusConflict)
				return
			}

			log.Printf("Cache reset failed: %v", err)
			http.Error(w, "Cache reset failed",
				http.StatusInternalServerError)
			return
		}

		writeCacheStats(w, service.Snapshot())
	}
}
