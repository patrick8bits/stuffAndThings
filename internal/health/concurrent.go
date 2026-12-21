package health

// FILE GUIDE: Concurrent health checking using goroutines, a WaitGroup, and a channel.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// indexedResult includes an original input index with the Result.
// Concurrency changes completion order; the index restores display order.
type indexedResult struct {
	index  int
	result Result
}

// CheckConcurrent starts one goroutine per target so network waits overlap.
// A WaitGroup waits for workers; a buffered channel transports results.
// Unlike shared-slice writes, channel sends make result ownership explicit.
// Total latency tends toward the slowest check, not the sum, when requests
// can overlap (plus scheduling/processing overhead).
func CheckConcurrent(
	ctx context.Context,
	client *http.Client,
	targets []Target,
) Report {

	started := time.Now()

	// A WaitGroup counts active goroutines. Add BEFORE launching each worker,
	// and Done is deferred inside the worker to ensure the count decreases.
	var wg sync.WaitGroup

	// Buffer up to one result per target so every worker can send without
	// waiting for the receiving loop; that loop starts only after wg.Wait().
	resultsChan := make(chan indexedResult, len(targets))

	for i, target := range targets {
		wg.Add(1)

		// 'go' launches a goroutine, not a dedicated OS thread.
		// Explicit parameters freeze this worker's index and Target values.
		go func(index int, target Target) {
			// defer executes on return, even if the worker exits early.
			defer wg.Done()

			result := Check(ctx, client, target)

			resultsChan <- indexedResult{
				index:  index,
				result: result,
			}
		}(i, target)
	}

	// Wait for all sends to complete BEFORE closing the results channel;
	// closing early would cause a panic if a worker tried to send.
	wg.Wait()

	// Closing signals that the subsequent range loop can finish once drained.
	close(resultsChan)

	// Preallocate a fixed-length slice; workers may have finished out of order.
	// The channel's index lets us place each report in the original target slot.
	results := make([]Result, len(targets))

	// range receives buffered items until the channel is both empty and closed.
	for item := range resultsChan {
		results[item.index] = item.result
	}

	elapsed := time.Since(started)

	return buildReport("concurrent", results, elapsed)
}
