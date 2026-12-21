// Package main: Application entry point. It starts the private health-check simulator, builds
// the HTTP route table, and serves the static site and JSON APIs. The Go standard
// library net/http package provides the web server; no web framework is required.
//
// Interview map: look for comments identifying the HTTP contract, Go language
// features, concurrency decisions, error handling, and test assertions.
package main

import (
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/patrick8bits/stuffAndThings/internal/cache"
	"github.com/patrick8bits/stuffAndThings/internal/health"
)

// main assembles infrastructure and starts the HTTP server. log.Fatal terminates
// the process on unrecoverable startup errors so orchestration can detect failure.
func main() {
	// Start a private listener for our simulated CDN servers.
	// Listen on loopback so the simulated CDN nodes are never public. Port 0 asks
	// the OS for a free ephemeral port, avoiding hardcoded port conflicts.
	listener, err := net.Listen("tcp", "127.0.0.1:0")

	if err != nil {
		log.Fatal(err)
	}

	// http.Server gives us control over listener and header read timeout.
	// ReadHeaderTimeout limits time spent waiting for request headers.
	simulator := &http.Server{
		Handler:           http.HandlerFunc(health.DemoHandler),
		ReadHeaderTimeout: 2 * time.Second,
	}

	defer simulator.Close()

	// The go keyword starts a goroutine: simulator.Serve runs concurrently
	// while main continues to configure and serve the public application.
	go func() {
		// Serve typically returns http.ErrServerClosed during normal shutdown.
		// Only unexpected errors are logged so normal teardown is not alarming.
		err := simulator.Serve(listener)

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Simulator error: %v", err)
		}
	}()

	simulatorURL := "http://" + listener.Addr().String()

	log.Println("CDN simulator starting at", simulatorURL)

	// All six demo targets share this private simulator and can represent distinct
	// response delays and health states without depending on real CDN hosts.
	targets := health.DemoTargets(simulatorURL)

	// Clone the default HTTP transport before customizing it, rather than changing
	// shared global transport settings. Disabling proxies keeps local simulation local.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil

	// A single client reuses connections via its transport. Its timeout puts an
	// upper bound on one HTTP operation independent of handler-level cancellation.
	client := &http.Client{
		Transport: transport,
		Timeout:   2 * time.Second,
	}

	// Configure our website and API routes.
	// ServeMux maps URL patterns to handlers. More specific API routes take
	// precedence over the catch-all static-file handler registered at "/".
	mux := http.NewServeMux()

	// Static files are served relative to the process working directory. Docker
	// uses /app as WORKDIR and copies the web/ directory there.
	fileServer := http.FileServer(http.Dir("./web"))

	mux.Handle("/", fileServer)
	mux.HandleFunc("/api/sort", sortHandler)
	mux.HandleFunc("/api/sort/source", sortSourceHandler)
	mux.HandleFunc("/api/health", newHealthHandler(client, targets))
	mux.HandleFunc("/api/health/source", healthSourceHandler)
	// A single service instance is shared by all cache handlers; capacity 3 makes
	// LRU eviction easy to demonstrate in a small UI. Workload runs use fresh caches.
	cacheService, err := cache.NewDemoService(3)
	if err != nil {
		log.Fatal(err)
	}

	mux.HandleFunc("/api/cache", newCacheHandler(cacheService))
	mux.HandleFunc("/api/cache/workload", newCacheWorkloadHandler())
	mux.HandleFunc("/api/cache/stats", newCacheStatsHandler(cacheService))
	mux.HandleFunc("/api/cache/reset", newCacheResetHandler(cacheService))
	mux.HandleFunc("/api/cache/order", newCacheOrderHandler(cacheService))
	mux.HandleFunc("/api/cache/source", cacheSourceHandler)

	// Configuration via an environment variable follows the twelve-factor pattern.
	// Local development defaults to loopback; Docker sets LISTEN_ADDR=:8080 so the
	// container network interface accepts connections forwarded by Docker.
	address := os.Getenv("LISTEN_ADDR")

	if address == "" {
		address = "127.0.0.1:8080"
	}

	log.Printf("Server listening on %s", address)

	// ListenAndServe blocks while handling requests in separate goroutines.
	// It returns only after failure or server shutdown; the following log.Fatal
	// reports that termination as a process error.
	err = http.ListenAndServe(address, mux)

	if err != nil {
		log.Fatal(err)
	}
}
