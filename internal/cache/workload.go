package cache

// FILE GUIDE: A deterministic request sequence makes cache-size comparisons repeatable.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"fmt"
	"time"
)

// A repeatable workload used to demonstrate cache behavior.
// This fixed input mixes repeated keys and one new key to trigger eviction.
// Capacity 3 produces 7 hits, 5 misses, and 2 evictions in the current demo.
var demoRequests = []string{
	"/video/a",
	"/video/b",
	"/video/c",
	"/video/a",
	"/video/b",
	"/video/c",
	"/video/a",
	"/video/b",
	"/video/c",
	"/video/d",
	"/video/a",
	"/video/d",
}

// WorkloadReport exposes per-request origin/cache sources, final counters,
// overall hit percentage, and elapsed execution time to the dashboard.
type WorkloadReport struct {
	Requests   []FetchResult `json:"requests"`
	Stats      Stats         `json:"stats"`
	HitRatePct float64       `json:"hit_rate_pct"`
	TotalMS    int64         `json:"total_ms"`
}

// RunDemoWorkload executes a fixed sequence against a fresh cache.
// RunDemoWorkload creates a fresh Service per run so tests and UI requests
// start with identical empty-cache state. It runs requests sequentially,
// which isolates LRU capacity effects from concurrent-request coalescing.
func RunDemoWorkload(
	ctx context.Context,
	capacity int,
) (WorkloadReport, error) {

	service, err := NewDemoService(capacity)
	if err != nil {
		return WorkloadReport{}, err
	}

	// Reserve capacity for all 12 results, avoiding repeated slice growth.
	results := make([]FetchResult, 0, len(demoRequests))

	started := time.Now()

	// Repeatedly call the REAL Service.Fetch to exercise Get, Put, and LRU.
	// A context error aborts the report promptly rather than returning partial data.
	for _, key := range demoRequests {
		result, err := service.Fetch(ctx, key)

		if err != nil {
			return WorkloadReport{}, fmt.Errorf(
				// Wrap the error with the failing key but preserve its identity via %w,
				// so callers can still use errors.Is for deadlines/cancellation.
				"fetch %s: %w",
				key,
				err,
			)
		}

		results = append(results, result)
	}

	stats := service.Snapshot()

	// Every Cache.Get contributes exactly one hit OR miss in this workload.
	totalRequests := stats.Hits + stats.Misses

	hitRate := 0.0

	// Guard against division by zero. Convert ints to float64 BEFORE division
	// to obtain a fractional percentage instead of truncated integer division.
	if totalRequests > 0 {
		hitRate = float64(stats.Hits) /
			float64(totalRequests) * 100
	}

	return WorkloadReport{
		Requests:   results,
		Stats:      stats,
		HitRatePct: hitRate,
		TotalMS:    time.Since(started).Milliseconds(),
	}, nil
}
