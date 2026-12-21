package cache

// FILE GUIDE: Simulated slower origin storage demonstrates why edge caching helps.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrOriginNotFound is a sentinel error: callers use errors.Is to detect it
// even when wrapped in extra context by fmt.Errorf("%w", err).
var ErrOriginNotFound = errors.New("origin object not found")

// Origin stores a fixed key/value map and an artificial fetch delay.
// This is an in-memory demo, NOT a networked production origin.
type Origin struct {
	objects map[string]string
	delay   time.Duration
}

// NewDemoOrigin creates our simulated content origin.
// NewDemoOrigin supplies deterministic content and 250ms latency.
// No external API, database, or internet access is required to test caching.
func NewDemoOrigin() *Origin {
	return &Origin{
		objects: map[string]string{
			"/video/a": "Video content A",
			"/video/b": "Video content B",
			"/video/c": "Video content C",
			"/video/d": "Video content D",
			"/video/e": "Video content E",
		},
		delay: 250 * time.Millisecond,
	}
}

// Fetch retrieves an object from the simulated origin.
// Fetch simulates a remote lookup with context-aware waiting.
// It returns the requested value or an error; the pointer receiver accesses
// this Origin instance's shared configuration.
func (o *Origin) Fetch(
	ctx context.Context,
	key string,
) (string, error) {

	// A Go map's second return value indicates whether the key exists.
	// An unknown key returns an identifiable wrapped error immediately.
	value, found := o.objects[key]

	if !found {
		return "", fmt.Errorf(
			// %w is important: it wraps the sentinel so errors.Is still works.
			// Plain %v would format text but lose error identity.
			"%w: %s",
			ErrOriginNotFound,
			key,
		)
	}

	// time.NewTimer sends on its C channel once the configured delay elapses.
	// Stop it on return to release timer resources.
	timer := time.NewTimer(o.delay)
	defer timer.Stop()

	// select waits for timer expiration OR context cancellation.
	// That makes fetches abortable rather than using an unconditional Sleep.
	select {
	case <-timer.C:
		return value, nil

	case <-ctx.Done():
		return "", ctx.Err()
	}
}
