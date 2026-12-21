package health

// FILE GUIDE: Compare sequential and concurrent results for the same simulated fleet.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestCheckConcurrent checks that concurrency improves orchestration
// without changing logical results or target ordering.
// It records performance as a diagnostic instead of asserting a fragile
// wall-clock speedup threshold.
func TestCheckConcurrent(t *testing.T) {
	// httptest.NewServer starts a real local HTTP server for integration-style
	// request testing; no external network or credentials are needed.
	server := httptest.NewServer(
		http.HandlerFunc(DemoHandler),
	)

	defer server.Close()

	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	targets := DemoTargets(server.URL)

	// Run the same targets in both modes for an apples-to-apples comparison.
	sequential := CheckSequential(
		context.Background(),
		client,
		targets,
	)

	concurrent := CheckConcurrent(
		context.Background(),
		client,
		targets,
	)

	if concurrent.Mode != "concurrent" {
		t.Errorf("Unexpected mode: %s", concurrent.Mode)
	}

	if concurrent.Total != 6 {
		t.Errorf("Expected 6 servers, got %d",
			concurrent.Total)
	}

	if concurrent.Healthy != 5 {
		t.Errorf("Expected 5 healthy servers, got %d",
			concurrent.Healthy)
	}

	if concurrent.Unhealthy != 1 {
		t.Errorf("Expected 1 unhealthy server, got %d",
			concurrent.Unhealthy)
	}

	if len(concurrent.Results) != len(targets) {
		t.Fatalf("Incorrect number of results")
	}

	// Compare each result to the sequential entry at the SAME index.
	// This catches accidental completion-order output from goroutines.
	for i, result := range concurrent.Results {
		expected := sequential.Results[i]

		if result.Name != expected.Name {
			t.Errorf("Incorrect result order at index %d", i)
		}

		if result.Status != expected.Status {
			t.Errorf("Status mismatch for %s", result.Name)
		}

		if result.HTTPStatus != expected.HTTPStatus {
			t.Errorf("HTTP status mismatch for %s", result.Name)
		}
	}

	t.Logf("Sequential: %d ms", sequential.TotalMS)
	t.Logf("Concurrent: %d ms", concurrent.TotalMS)

	// Avoid division by zero when rounding to integer milliseconds yields 0.
	// The speedup is informative; we do not fail the test based on timing.
	if concurrent.TotalMS > 0 {
		speedup := float64(sequential.TotalMS) /
			float64(concurrent.TotalMS)

		t.Logf("Performance improvement: %.2fx", speedup)
	}
}
