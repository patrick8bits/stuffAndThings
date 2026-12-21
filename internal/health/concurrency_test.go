package health

// FILE GUIDE: A minimal test of WaitGroup, buffered channels, and goroutine concurrency.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"sync"
	"testing"
	"time"
)

// TestConcurrencyBasics spawns three independent tasks that each wait 500 ms.
// Their waits should overlap; the assertion checks completion, not timing
// (which can be unreliable on a heavily loaded test runner).
func TestConcurrencyBasics(t *testing.T) {
	started := time.Now()

	var wg sync.WaitGroup

	// A buffer sized to the worker count means no sender blocks while the
	// main goroutine is still waiting on the WaitGroup.
	results := make(chan string, 3)

	for i := 0; i < 3; i++ {
		// Register a pending task before calling 'go'; this avoids a Wait/Add race.
		wg.Add(1)

		// The parameter demonstrates passing a loop value to an anonymous goroutine.
		// Here id is unused by the task, but it shows the closure's input pattern.
		go func(id int) {
			defer wg.Done()

			time.Sleep(500 * time.Millisecond)

			results <- "Task completed"
		}(i)
	}

	// Only after every worker finishes is it safe to close the channel.
	wg.Wait()

	close(results)

	completed := 0

	// The receiver drains all three strings and exits when the channel closes.
	for result := range results {
		t.Log(result)
		completed++
	}

	if completed != 3 {
		t.Errorf("Expected 3 results, got %d", completed)
	}

	t.Logf("Total execution time: %v", time.Since(started))
}
