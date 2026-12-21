package cache

// FILE GUIDE: The cache-aside service coordinates hits, misses, concurrent fetches, and resets.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrResetBusy signals that Reset refused to run while origin work is active.
// Using a sentinel lets HTTP handlers map this to a conflict status (409).
var ErrResetBusy = errors.New(
	"cannot reset cache while origin fetches are in progress",
)

// Tracks one origin fetch that other requests can share.
// inFlight represents a single shared origin request for one cache key.
// done is closed to broadcast completion; value/err store its outcome.
// This implements same-key request coalescing (cache stampede reduction).
type inFlight struct {
	done  chan struct{}
	value string
	err   error
}

// Service owns a Cache, a simulated Origin, and a registry of pending keys.
// Its mutex protects the inFlight map AND cache pointer replacement on reset.
// Cache has a separate mutex for its own map/list/counters.
type Service struct {
	mu       sync.Mutex
	cache    *Cache
	origin   *Origin
	inFlight map[string]*inFlight
}

// FetchResult is returned to the frontend. Source tells WHERE the value
// came from: cache (hit), origin (first miss), or shared (joined an active miss).
type FetchResult struct {
	Key       string `json:"key"`
	Content   string `json:"content"`
	Source    string `json:"source"`
	LatencyMS int64  `json:"latency_ms"`
}

// NewDemoService creates a CDN cache with a simulated origin.
// NewDemoService wires the cache and origin together (composition).
// The constructor returns an error for invalid cache capacity.
func NewDemoService(capacity int) (*Service, error) {
	cache, err := New(capacity)
	if err != nil {
		return nil, err
	}

	return &Service{
		cache:    cache,
		origin:   NewDemoOrigin(),
		inFlight: make(map[string]*inFlight),
	}, nil
}

// Fetch retrieves content from the cache or origin.
// Overlapping misses for the same key share one origin fetch.
// Fetch implements cache-aside: read cache; on miss fetch origin; then store.
// Same-key concurrent misses wait on ONE inFlight record, avoiding a stampede.
// The service lock also makes the cache check + pending registration atomic.
// IMPORTANT tradeoff: shared fetch uses the FIRST request's context; if that
// request is cancelled, waiting callers receive its failure too.
func (s *Service) Fetch(
	ctx context.Context,
	key string,
) (FetchResult, error) {

	// Honor an already-cancelled context BEFORE doing any work.
	if err := ctx.Err(); err != nil {
		return FetchResult{}, err
	}

	started := time.Now()

	// Lock across cache lookup and inFlight registration so two goroutines
	// cannot both decide to initiate the same origin fetch.
	s.mu.Lock()

	// First, check the local cache.
	// This Cache.Get takes its own mutex and increments Hits or Misses.
	// Every call (including shared waiters) contributes a cache lookup statistic.
	value, found := s.cache.Get(key)

	// Fast path: release service lock before returning a cached value.
	// No origin fetch or shared waiting is needed.
	if found {
		s.mu.Unlock()

		return FetchResult{
			Key:       key,
			Content:   value,
			Source:    "cache",
			LatencyMS: time.Since(started).Milliseconds(),
		}, nil
	}

	// Is someone already fetching this object?
	// A first miss is already fetching this key. Unlock BEFORE waiting.
	// Otherwise the leader could not acquire s.mu to publish completion.
	if pending, exists := s.inFlight[key]; exists {
		s.mu.Unlock()

		select {
		// A waiting caller can independently give up without cancelling
		// the underlying leader fetch on behalf of everyone else.
		case <-ctx.Done():
			return FetchResult{}, ctx.Err()

			// Channel close wakes all waiters (broadcast). Closing the channel
			// also provides synchronization so reading pending.value/err is safe.
		case <-pending.done:
			if err := ctx.Err(); err != nil {
				return FetchResult{}, err
			}

			if pending.err != nil {
				return FetchResult{}, pending.err
			}

			return FetchResult{
				Key:       key,
				Content:   pending.value,
				Source:    "shared",
				LatencyMS: time.Since(started).Milliseconds(),
			}, nil
		}
	}

	// We're the first requester: register this origin fetch.
	// Create one unbuffered done channel; the leader never sends a value.
	// It closes the channel once the origin result is stored.
	pending := &inFlight{
		done: make(chan struct{}),
	}

	// Register BEFORE unlocking, so later requests see this pending fetch.
	s.inFlight[key] = pending
	s.mu.Unlock()

	// Network work happens outside the mutex.
	// Potentially slow origin I/O happens with the service mutex released;
	// this lets unrelated keys and cache hits make progress concurrently.
	value, err := s.origin.Fetch(ctx, key)

	// Re-check cancellation after the origin responds, avoiding a cache Put
	// when the leader's context was cancelled during the fetch.
	if err == nil {
		err = ctx.Err()
	}

	s.mu.Lock()

	// Reacquire the service lock before updating cache and publishing the
	// result. A running Reset cannot swap the cache object mid-publication.
	if err == nil {
		s.cache.Put(key, value)
	}

	// Publish the result to all waiting requests.
	// Set result fields BEFORE closing done: waiters must see complete data.
	// Delete the registry entry so a later miss can start a fresh fetch.
	pending.value = value
	pending.err = err

	delete(s.inFlight, key)
	// Closing this channel is a one-to-many completion notification.
	// A channel can only be closed once; only the leader closes it.
	close(pending.done)

	s.mu.Unlock()

	if err != nil {
		return FetchResult{}, err
	}

	return FetchResult{
		Key:       key,
		Content:   value,
		Source:    "origin",
		LatencyMS: time.Since(started).Milliseconds(),
	}, nil
}

// Snapshot returns the current cache statistics.
// Snapshot holds the service mutex while reading the current Cache.
// This is necessary because Reset replaces the Cache pointer.
func (s *Service) Snapshot() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.cache.Snapshot()
}

// Reset clears cached objects and resets statistics.
// Reset swaps in a fresh cache (and zeroed statistics) of the same capacity.
// Rather than interfere with active origin work, it rejects that case.
func (s *Service) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Reject resets while origin fetches are running.
	// Never reset while a leader might publish into the replaced cache.
	// ErrResetBusy lets the HTTP handler respond with 409 Conflict.
	if len(s.inFlight) > 0 {
		return ErrResetBusy
	}

	capacity := s.cache.Snapshot().Capacity

	freshCache, err := New(capacity)
	if err != nil {
		return err
	}

	s.cache = freshCache

	return nil
}

// KeysLRU returns the current cache ordering safely.
// KeysLRU returns a safe ordering snapshot for the visualizer.
// The service mutex prevents Reset replacing the cache during the read.
func (s *Service) KeysLRU() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.cache.KeysLRU()
}
