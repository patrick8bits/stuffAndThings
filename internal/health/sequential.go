package health

// FILE GUIDE: Sequential health checking and shared report summarization.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"net/http"
	"time"
)

// Report is the result object returned to the browser by the API.
// JSON tags use snake_case for frontend compatibility.
type Report struct {
	Mode      string   `json:"mode"`
	Results   []Result `json:"results"`
	TotalMS   int64    `json:"total_ms"`
	Total     int      `json:"total"`
	Healthy   int      `json:"healthy"`
	Unhealthy int      `json:"unhealthy"`
}

// CheckSequential sends checks one after another on the calling goroutine.
// For N similarly slow targets, total time tends toward the sum of latencies.
// It provides the baseline against which CheckConcurrent can be compared.
func CheckSequential(
	ctx context.Context,
	client *http.Client,
	targets []Target,
) Report {

	started := time.Now()

	// Make a zero-length slice but reserve capacity for the expected results.
	// Capacity avoids repeated growth allocations while append builds the list.
	results := make([]Result, 0, len(targets))

	// Range preserves target order, so no index-reordering step is needed.
	for _, target := range targets {
		result := Check(ctx, client, target)

		results = append(results, result)
	}

	elapsed := time.Since(started)

	return buildReport("sequential", results, elapsed)
}

// Build a summary from the individual health check results.
// buildReport is shared by both execution modes to calculate identical metrics.
// All statuses other than 'healthy' count as unhealthy, including timeouts
// and cancellations; this is intentional for the simplified dashboard.
func buildReport(
	mode string,
	results []Result,
	elapsed time.Duration,
) Report {

	report := Report{
		Mode:    mode,
		Results: results,
		// Converting Duration to integer milliseconds is convenient for JSON.
		// Very fast calls may legitimately produce 0 ms due to truncation.
		TotalMS: elapsed.Milliseconds(),
		Total:   len(results),
	}

	for _, result := range results {
		if result.Status == "healthy" {
			report.Healthy++
		} else {
			report.Unhealthy++
		}
	}

	return report
}
