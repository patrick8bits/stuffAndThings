package cache

// FILE GUIDE: Concurrency tests cover race-free LRU access and same-key fetch coalescing.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"sync"
	"testing"
)

// Verify that concurrent Get and Put calls are safe.
// TestConcurrentLRUAccess stresses one Cache from 20 goroutines x 50 calls.
// Run 'go test -race ./...' to detect unsafe unsynchronized map/list access;
// normal correctness checks alone cannot prove absence of data races.
func TestConcurrentLRUAccess(t *testing.T) {
	c, err := New(3)
	if err != nil {
		t.Fatal(err)
	}

	keys := []string{
		"/video/a",
		"/video/b",
		"/video/c",
		"/video/d",
		"/video/e",
	}

	// Constants make concurrency test intensity explicit: 1,000 Gets total.
	const workers = 20
	const iterations = 50

	var wg sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)

		// Each goroutine works on shared Cache but computes keys locally.
		// Mutexes in Cache.Get and Cache.Put coordinate those operations.
		go func(id int) {
			defer wg.Done()

			for i := 0; i < iterations; i++ {
				key := keys[(id+i)%len(keys)]

				c.Put(key, "content")
				c.Get(key)
			}
		}(worker)
	}

	wg.Wait()

	stats := c.Snapshot()

	// Each worker called Get exactly 50 times.
	// Hits + Misses must equal Gets, regardless of interleaving.
	// Do NOT assert an exact hit count, which depends on worker scheduling.
	expectedGets := workers * iterations

	actualGets := stats.Hits + stats.Misses

	if actualGets != expectedGets {
		t.Errorf(
			"Expected %d lookups, got %d",
			expectedGets,
			actualGets,
		)
	}

	if stats.Size > stats.Capacity {
		t.Errorf(
			"Cache exceeded capacity: %+v",
			stats,
		)
	}

	t.Logf("Concurrent cache statistics: %+v", stats)
}

// Demonstrate simultaneous misses for the same object.
// TestConcurrentSameObject sends 10 requests to one missing key.
// The inFlight registry should ensure exactly ONE caller fetches from origin;
// other requests can join it or observe the subsequently cached value.
func TestConcurrentSameObject(t *testing.T) {
	service, err := NewDemoService(3)
	if err != nil {
		t.Fatal(err)
	}

	const requests = 10

	type outcome struct {
		result FetchResult
		err    error
	}

	// Buffer one outcome per worker so results can be sent before the
	// main goroutine begins receiving them.
	outcomes := make(chan outcome, requests)
	// Closing a start channel broadcasts readiness to all workers at once.
	// It encourages overlap without relying on arbitrary sleeps.
	start := make(chan struct{})

	var wg sync.WaitGroup

	for i := 0; i < requests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// Wait until all workers may begin together.
			<-start

			result, err := service.Fetch(
				context.Background(),
				"/video/a",
			)

			outcomes <- outcome{
				result: result,
				err:    err,
			}
		}()
	}

	// Release all workers at approximately the same time.
	// Broadcast a simultaneous start; no values are sent on the channel.
	close(start)

	wg.Wait()
	close(outcomes)

	originFetches := 0

	for item := range outcomes {
		if item.err != nil {
			t.Errorf("Fetch failed: %v", item.err)
			continue
		}

		if item.result.Content != "Video content A" {
			t.Errorf("Unexpected content: %s",
				item.result.Content)
		}

		if item.result.Source == "origin" {
			originFetches++
		}
	}

	stats := service.Snapshot()

	if stats.Hits+stats.Misses != requests {
		t.Errorf("Expected %d lookups, got %+v",
			requests, stats)
	}

	if stats.Size != 1 {
		t.Errorf("Expected one cached object, got %d",
			stats.Size)
	}

	t.Logf("Simultaneous client requests: %d", requests)
	t.Logf("Origin fetches: %d", originFetches)
	t.Logf("Cache statistics: %+v", stats)

	// Only one leader should report Source == "origin". Others may be
	// "shared" or "cache", depending on their scheduling.
	if originFetches != 1 {
		t.Errorf(
			"Expected exactly 1 origin fetch, got %d",
			originFetches,
		)
	}
}
