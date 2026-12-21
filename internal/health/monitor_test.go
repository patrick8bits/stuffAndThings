package health

// FILE GUIDE: Table-driven HTTP health checks exercise multiple HTTP response classes.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestCheck tests healthy (200) and unhealthy (503/500) status classification.
// We inject an HTTP client and local test server for repeatable behavior.
func TestCheck(t *testing.T) {
	// Each test case specifies an HTTP status and expected domain status.
	tests := []struct {
		name           string
		httpStatus     int
		expectedStatus string
	}{
		{
			"Healthy server",
			http.StatusOK,
			"healthy",
		},
		{
			"Unhealthy server",
			http.StatusServiceUnavailable,
			"unhealthy",
		},
		{
			"Internal server error",
			http.StatusInternalServerError,
			"unhealthy",
		},
	}

	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// The handler writes each desired HTTP status; defer closes the local
			// server when this subtest ends to avoid leaking listeners.
			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {
						w.WriteHeader(tt.httpStatus)
					},
				),
			)

			defer server.Close()

			target := Target{
				Name: "test-server",
				URL:  server.URL,
			}

			// Call the real Check function against the local HTTP server.
			result := Check(
				context.Background(),
				client,
				target,
			)

			if result.Status != tt.expectedStatus {
				t.Errorf("Expected %s, got %s",
					tt.expectedStatus, result.Status)
			}

			if result.HTTPStatus != tt.httpStatus {
				t.Errorf("Expected HTTP %d, got %d",
					tt.httpStatus, result.HTTPStatus)
			}

			t.Logf("Status: %s, HTTP: %d, Latency: %d ms",
				result.Status,
				result.HTTPStatus,
				result.LatencyMS)
		})
	}
}
