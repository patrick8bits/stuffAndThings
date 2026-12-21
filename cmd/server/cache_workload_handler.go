// Package main: Runs a deterministic sequence of cache requests against a fresh service to
// compare hit rate, evictions, and total time at different cache capacities.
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
	"strconv"
	"time"

	"github.com/patrick8bits/stuffAndThings/internal/cache"
)

// newCacheWorkloadHandler returns a closure with its own semaphore. There is
// no shared cache service argument because each run constructs a fresh cache.
func newCacheWorkloadHandler() http.HandlerFunc {
	// Allow at most two simultaneous workload runs.
	// Only two concurrent benchmark-style demo runs are admitted. This avoids
	// allowing visitors to generate unlimited simulated origin work.
	slots := make(chan struct{}, 2)

	return func(w http.ResponseWriter, r *http.Request) {
		// Method guard enforces the public API contract before parsing or
		// performing work. HTTP 405 and Allow help clients correct their requests.
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed",
				http.StatusMethodNotAllowed)
			return
		}

		// Default to a cache capacity of three objects.
		// A default capacity keeps the URL optional; restricting the override to
		// 1..5 makes comparison predictable and limits the demonstration workload.
		capacity := 3

		if raw := r.URL.Query().Get("capacity"); raw != "" {
			// strconv.Atoi converts a decimal query string to int. The code checks
			// conversion errors and range before creating the cache.
			parsed, err := strconv.Atoi(raw)

			if err != nil || parsed < 1 || parsed > 5 {
				http.Error(w, "Capacity must be between 1 and 5",
					http.StatusBadRequest)
				return
			}

			capacity = parsed
		}

		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Workload service busy",
				http.StatusServiceUnavailable)
			return
		}

		// Bound the entire 12-request run to five seconds. Each run inherits the
		// request context, so disconnects can cancel the simulated workload.
		ctx, cancel := context.WithTimeout(
			r.Context(),
			5*time.Second,
		)
		defer cancel()

		// This is a deterministic *sequential* workload, not a load test; it
		// compares how cache capacity affects hits and evictions.
		report, err := cache.RunDemoWorkload(ctx, capacity)

		if err != nil {
			status := http.StatusInternalServerError

			if errors.Is(err, context.DeadlineExceeded) {
				status = http.StatusGatewayTimeout
			}

			log.Printf("Cache workload failed: %v", err)
			http.Error(w, "Cache workload failed", status)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")

		// Send structured metrics directly to the browser; Encode handles nested
		// request results, stats, hit rate, and elapsed duration.
		if err := json.NewEncoder(w).Encode(report); err != nil {
			log.Printf("Workload response encoding failed: %v", err)
		}
	}
}
