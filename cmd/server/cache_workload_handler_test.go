// Package main: Table-driven tests for workload endpoints and known cache outcomes.
// A fixed request sequence makes the expected counts deterministic.
//
// Interview map: look for comments identifying the HTTP contract, Go language
// features, concurrency decisions, error handling, and test assertions.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/patrick8bits/stuffAndThings/internal/cache"
)

// TestCacheWorkloadHandler uses a table of positive and negative cases.
// The fixture contains expected status codes and cache counters.
func TestCacheWorkloadHandler(t *testing.T) {
	handler := newCacheWorkloadHandler()

	// Anonymous struct fields define the scenario name, method, URL, and
	// expected metrics; adding a case does not require another test function.
	tests := []struct {
		name          string
		method        string
		url           string
		expectedHTTP  int
		expectedCap   int
		expectedHits  int
		expectedMiss  int
		expectedEvict int
	}{
		{
			"Default capacity",
			"GET",
			"/api/cache/workload",
			200, 3, 7, 5, 2,
		},
		{
			"Larger cache",
			"GET",
			"/api/cache/workload?capacity=5",
			200, 5, 8, 4, 0,
		},
		{
			"Zero capacity",
			"GET",
			"/api/cache/workload?capacity=0",
			400, 0, 0, 0, 0,
		},
		{
			"Capacity too large",
			"GET",
			"/api/cache/workload?capacity=6",
			400, 0, 0, 0, 0,
		},
		{
			"Invalid capacity",
			"GET",
			"/api/cache/workload?capacity=abc",
			400, 0, 0, 0, 0,
		},
		{
			"Unsupported method",
			"POST",
			"/api/cache/workload",
			405, 0, 0, 0, 0,
		},
	}

	// t.Run creates named subtests; failures identify the capacity or bad-input
	// case instead of only reporting the parent test name.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(
				tt.method, tt.url, nil,
			)

			recorder := httptest.NewRecorder()
			handler(recorder, request)

			if recorder.Code != tt.expectedHTTP {
				t.Fatalf("Expected HTTP %d, got %d",
					tt.expectedHTTP, recorder.Code)
			}

			// Only successful responses contain a workload report. Error responses
			// are plain HTTP errors, so decoding them as JSON would be incorrect.
			if tt.expectedHTTP != http.StatusOK {
				return
			}

			var report cache.WorkloadReport

			if err := json.NewDecoder(recorder.Body).
				Decode(&report); err != nil {
				t.Fatal(err)
			}

			// The fixed workload deliberately executes 12 requests. This assertion
			// prevents silent changes to the experiment from altering expected metrics.
			if len(report.Requests) != 12 {
				t.Errorf("Expected 12 requests, got %d",
					len(report.Requests))
			}

			stats := report.Stats

			if stats.Capacity != tt.expectedCap ||
				stats.Hits != tt.expectedHits ||
				stats.Misses != tt.expectedMiss ||
				stats.Evictions != tt.expectedEvict {

				t.Errorf("Unexpected cache statistics: %+v",
					stats)
			}

			t.Logf("Capacity: %d, hits: %d, misses: %d",
				stats.Capacity, stats.Hits, stats.Misses)
			t.Logf("Hit ratio: %.1f%%", report.HitRatePct)
		})
	}
}
