package health

// FILE GUIDE: An in-process artificial CDN fleet makes latency and failure behavior reproducible.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"net/http"
	"strings"
	"time"
)

// simulatedServer defines a fake node, its response delay, and HTTP status.
// Lowercase fields keep this data internal to the health package.
type simulatedServer struct {
	name   string
	delay  time.Duration
	status int
}

// Six synthetic endpoints exercise healthy/unhealthy and different latencies.
// No real production servers are contacted; the demonstration is self-contained.
var demoFleet = []simulatedServer{
	{"cdn-den-01", 120 * time.Millisecond, http.StatusOK},
	{"cdn-den-02", 180 * time.Millisecond, http.StatusOK},
	{"cdn-chi-01", 250 * time.Millisecond, http.StatusOK},
	{"cdn-nyc-01", 340 * time.Millisecond, http.StatusOK},
	{"cdn-lax-01", 500 * time.Millisecond, http.StatusServiceUnavailable},
	{"cdn-sea-01", 210 * time.Millisecond, http.StatusOK},
}

// Generate health check targets for our simulated fleet.
// DemoTargets returns API-facing Target entries for the fake fleet.
// Base URL comes from the private HTTP listener in cmd/server/main.go.
func DemoTargets(baseURL string) []Target {
	targets := make([]Target, 0, len(demoFleet))

	// Remove trailing slashes so concatenation does not produce double slashes.
	baseURL = strings.TrimRight(baseURL, "/")

	// Find the matching synthetic endpoint by its /sim/<name> path.
	for _, server := range demoFleet {
		targets = append(targets, Target{
			Name: server.name,
			URL:  baseURL + "/sim/" + server.name,
		})
	}

	return targets
}

// Simulate an HTTP response from a CDN server.
// DemoHandler simulates a requested CDN target with delayed HTTP status.
// An HTTP handler is a function taking ResponseWriter and *Request.
func DemoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method not allowed",
			http.StatusMethodNotAllowed)
		return
	}

	for _, server := range demoFleet {
		if r.URL.Path != "/sim/"+server.name {
			continue
		}

		// Use a timer and select instead of time.Sleep so client cancellation
		// can stop waiting promptly without wasting server work.
		timer := time.NewTimer(server.delay)
		defer timer.Stop()

		// select waits for whichever channel becomes ready first: the timer
		// or request cancellation. This is a central Go concurrency idiom.
		select {
		case <-timer.C:
			w.WriteHeader(server.status)

		case <-r.Context().Done():
			return
		}

		return
	}

	// Unknown simulated paths receive a standard HTTP 404 response.
	http.NotFound(w, r)
}
