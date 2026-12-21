// Package main: HTTP adapter for the simulated CDN health monitor. The same targets can be
// probed sequentially or concurrently to compare latency.
//
// Interview map: look for comments identifying the HTTP contract, Go language
// features, concurrency decisions, error handling, and test assertions.
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/patrick8bits/stuffAndThings/internal/health"
)

// newHealthHandler is a factory returning http.HandlerFunc, a function with
// signature func(http.ResponseWriter, *http.Request). It captures its injected
// HTTP client and simulated targets in a closure for future requests.
func newHealthHandler(
	client *http.Client,
	targets []health.Target,
) http.HandlerFunc {

	// A buffered channel with two slots is a semaphore: at most two health
	// checks can run at once. This bounds work on the public demo endpoint.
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

		// Query().Get selects the algorithm at request time: sequential issues one
		// HTTP check after another; concurrent overlaps checks with goroutines.
		mode := r.URL.Query().Get("mode")

		// Reject invalid modes before occupying a semaphore slot. A 400 response
		// means the client input is wrong, not an upstream failure.
		if mode != "sequential" && mode != "concurrent" {
			http.Error(w, "Invalid monitoring mode",
				http.StatusBadRequest)
			return
		}

		// Limit simultaneous monitoring requests.
		// A nonblocking select acquires one slot or immediately returns HTTP 503.
		// The deferred receive releases the slot on every later control path.
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Health monitor busy",
				http.StatusServiceUnavailable)
			return
		}

		// The context combines caller cancellation with a five-second budget for
		// the complete report. The deferred cancel releases associated resources.
		ctx, cancel := context.WithTimeout(
			r.Context(),
			5*time.Second,
		)

		defer cancel()

		// Both algorithms return the same Report shape. Selecting strategy here
		// keeps the browser API contract identical for either execution mode.
		var report health.Report

		// Switch dispatches to the internal implementation. The HTTP handler is
		// only an adapter; it should not contain monitoring algorithms.
		switch mode {
		case "sequential":
			report = health.CheckSequential(
				ctx, client, targets,
			)

		case "concurrent":
			report = health.CheckConcurrent(
				ctx, client, targets,
			)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")

		// Encode streams the report to the response, using struct tags for JSON
		// field names. Log any late encoding/write error for diagnostics.
		if err := json.NewEncoder(w).Encode(report); err != nil {
			log.Printf("Failed to encode health report: %v", err)
		}
	}
}
