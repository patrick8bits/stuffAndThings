package health

// FILE GUIDE: Distinguish client timeouts, context deadlines, and explicit cancellation.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestCheckTimeout runs a deliberately slow httptest server and verifies
// that Check classifies three distinct failure paths correctly.
func TestCheckTimeout(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				// The server respects request cancellation instead of always sleeping 2s;
				// this keeps the test fast and prevents unnecessary background work.
				select {
				case <-r.Context().Done():
					return

				case <-time.After(2 * time.Second):
					w.WriteHeader(http.StatusOK)
				}
			},
		),
	)

	defer server.Close()

	target := Target{
		Name: "slow-server",
		URL:  server.URL,
	}

	// http.Client.Timeout is a client-wide cap across its request execution.
	t.Run("Client timeout", func(t *testing.T) {
		client := &http.Client{
			Timeout: 100 * time.Millisecond,
		}

		result := Check(
			context.Background(),
			client,
			target,
		)

		if result.Status != "timeout" {
			t.Errorf("Expected timeout, got %s",
				result.Status)
		}

		t.Logf("Status: %s, latency: %d ms",
			result.Status, result.LatencyMS)
	})

	// context.WithTimeout creates a deadline for this specific operation.
	// Always call cancel (usually defer) to release context resources.
	t.Run("Context deadline", func(t *testing.T) {
		client := &http.Client{
			Timeout: 5 * time.Second,
		}

		ctx, cancel := context.WithTimeout(
			context.Background(),
			100*time.Millisecond,
		)

		defer cancel()

		result := Check(ctx, client, target)

		if result.Status != "timeout" {
			t.Errorf("Expected timeout, got %s",
				result.Status)
		}
	})

	// context.WithCancel lets a caller cancel deliberately, without a timer.
	// The expected status is 'cancelled', not 'timeout'.
	t.Run("Cancelled context", func(t *testing.T) {
		client := &http.Client{
			Timeout: 5 * time.Second,
		}

		ctx, cancel := context.WithCancel(
			context.Background(),
		)

		cancel()

		result := Check(ctx, client, target)

		if result.Status != "cancelled" {
			t.Errorf("Expected cancelled, got %s",
				result.Status)
		}
	})
}
