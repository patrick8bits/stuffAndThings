package cache

// FILE GUIDE: Origin tests verify success, missing keys, cancellation, and deadlines.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestOriginFetch verifies a known key returns the predefined value.
// Its timing log illustrates simulated origin latency; not an assertion.
func TestOriginFetch(t *testing.T) {
	origin := NewDemoOrigin()

	started := time.Now()

	value, err := origin.Fetch(
		context.Background(),
		"/video/a",
	)

	if err != nil {
		t.Fatal(err)
	}

	if value != "Video content A" {
		t.Errorf("Unexpected content: %s", value)
	}

	t.Logf("Origin fetch took %v", time.Since(started))
}

// TestOriginNotFound uses errors.Is to recognize a wrapped sentinel.
// This demonstrates why Fetch wraps missing-key errors with %w.
func TestOriginNotFound(t *testing.T) {
	origin := NewDemoOrigin()

	_, err := origin.Fetch(
		context.Background(),
		"/video/unknown",
	)

	if !errors.Is(err, ErrOriginNotFound) {
		t.Errorf("Expected ErrOriginNotFound, got %v", err)
	}
}

// TestOriginCancellation cancels ctx BEFORE Fetch.
// A cancelled context should prevent successful completion of the timer.
func TestOriginCancellation(t *testing.T) {
	origin := NewDemoOrigin()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	_, err := origin.Fetch(ctx, "/video/a")

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Expected cancellation, got %v", err)
	}
}

// TestOriginDeadline sets a deadline shorter than the 250ms origin delay.
// Expect context.DeadlineExceeded, distinct from explicit cancellation.
func TestOriginDeadline(t *testing.T) {
	origin := NewDemoOrigin()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Millisecond,
	)
	defer cancel()

	_, err := origin.Fetch(ctx, "/video/a")

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Expected deadline exceeded, got %v", err)
	}
}
