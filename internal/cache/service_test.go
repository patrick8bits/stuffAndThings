package cache

// FILE GUIDE: Service tests verify the cache-aside flow, LRU behavior, and failure contracts.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"errors"
	"testing"
)

// TestServiceMissThenHit checks the main CDN value proposition:
// first request reaches origin, second request gets the same content locally.
func TestServiceMissThenHit(t *testing.T) {
	service, err := NewDemoService(2)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	first, err := service.Fetch(ctx, "/video/a")
	if err != nil {
		t.Fatal(err)
	}

	second, err := service.Fetch(ctx, "/video/a")
	if err != nil {
		t.Fatal(err)
	}

	if first.Source != "origin" {
		t.Errorf("Expected origin, got %s", first.Source)
	}

	if second.Source != "cache" {
		t.Errorf("Expected cache, got %s", second.Source)
	}

	if first.Content != second.Content {
		t.Error("Cached content does not match origin")
	}

	// Both requests performed a Cache.Get: one miss and one hit.
	stats := service.Snapshot()

	if stats.Hits != 1 || stats.Misses != 1 {
		t.Errorf("Unexpected statistics: %+v", stats)
	}

	t.Logf("Origin: %d ms", first.LatencyMS)
	t.Logf("Cache: %d ms", second.LatencyMS)
	t.Logf("Statistics: %+v", stats)
}

// TestServiceEviction verifies that Service.Fetch correctly delegates
// recency and eviction behavior to the underlying LRU Cache.
func TestServiceEviction(t *testing.T) {
	service, err := NewDemoService(2)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// Populate both cache slots.
	for _, key := range []string{"/video/a", "/video/b"} {
		if _, err := service.Fetch(ctx, key); err != nil {
			t.Fatal(err)
		}
	}

	// Interleaved access changes eviction priority independently of insert order.
	// Make A the most recently used.
	if _, err := service.Fetch(ctx, "/video/a"); err != nil {
		t.Fatal(err)
	}

	// C should cause B to be evicted.
	if _, err := service.Fetch(ctx, "/video/c"); err != nil {
		t.Fatal(err)
	}

	stats := service.Snapshot()

	if stats.Evictions != 1 {
		t.Errorf("Expected 1 eviction, got %d",
			stats.Evictions)
	}

	// B must now come from the origin again.
	result, err := service.Fetch(ctx, "/video/b")
	if err != nil {
		t.Fatal(err)
	}

	if result.Source != "origin" {
		t.Errorf("Expected origin fetch for evicted B")
	}

	t.Logf("Statistics after re-fetch: %+v",
		service.Snapshot())
}

// TestServiceErrors checks invalid capacity, unknown origin key, and
// pre-cancelled context error propagation.
func TestServiceErrors(t *testing.T) {
	if _, err := NewDemoService(0); err == nil {
		t.Error("Expected invalid capacity error")
	}

	service, err := NewDemoService(2)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.Fetch(
		context.Background(),
		"/video/unknown",
	)

	// errors.Is checks identity through fmt.Errorf("%w") wrapping.
	if !errors.Is(err, ErrOriginNotFound) {
		t.Errorf("Expected origin not found, got %v", err)
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	_, err = service.Fetch(ctx, "/video/a")

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Expected cancellation, got %v", err)
	}
}
