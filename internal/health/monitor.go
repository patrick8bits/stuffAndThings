package health

// FILE GUIDE: The shared HTTP health-check primitive and its JSON-facing result models.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Target identifies the logical CDN endpoint and the URL to probe.
// Exported fields are required by Go's encoding/json encoder.
type Target struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Result captures an endpoint's observed status and request latency.
// HTTPStatus remains zero if no HTTP response arrived.
type Result struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	HTTPStatus int    `json:"http_status"`
	LatencyMS  int64  `json:"latency_ms"`
}

// Check performs one HTTP GET with cancellation and error classification.
// The context lets a caller impose a deadline or cancel in-flight work;
// it travels with the request through http.NewRequestWithContext.
// The http.Client is injected for reuse and testability.
func Check(
	ctx context.Context,
	client *http.Client,
	target Target,
) Result {

	// Default to unreachable so construction or transport failures are visible
	// even if the request never reaches an HTTP server.
	result := Result{
		Name:   target.Name,
		Status: "unreachable",
	}

	// Create an HTTP request tied to ctx rather than using http.Get.
	// This permits sequential/concurrent orchestrators to share a cancellation scope.
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		target.URL,
		nil,
	)

	if err != nil {
		return result
	}

	// Start the stopwatch immediately before the network call.
	// Latency measures the HTTP request, not report assembly or JSON encoding.
	started := time.Now()

	// Do blocks until headers arrive or an error/deadline occurs; its client
	// may have its own timeout independent of the supplied context.
	response, err := client.Do(request)

	result.LatencyMS = time.Since(started).Milliseconds()

	if err != nil {
		// errors.Is tests wrapped sentinel context errors, while errors.As extracts
		// a matching net.Error interface to check transport-level timeouts.
		var netErr net.Error

		switch {
		case errors.Is(err, context.Canceled):
			result.Status = "cancelled"

		case errors.Is(err, context.DeadlineExceeded):
			result.Status = "timeout"

		case errors.As(err, &netErr) && netErr.Timeout():
			result.Status = "timeout"
		}

		return result
	}

	// Always close the response body to release its resources.
	// A real client may also consume the body if connection reuse matters.
	defer response.Body.Close()

	result.HTTPStatus = response.StatusCode

	// This demo treats exactly HTTP 200 as healthy. Other response codes,
	// including redirects, are classified as unhealthy by design.
	if response.StatusCode == http.StatusOK {
		result.Status = "healthy"
	} else {
		result.Status = "unhealthy"
	}

	return result
}
