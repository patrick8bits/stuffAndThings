package cache

// FILE GUIDE: The least-recently-used cache uses a hash map plus a doubly linked list.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"container/list"
	"errors"
	"sync"
)

// entry is the payload stored inside each linked-list node.
// The map stores pointers to list.Element nodes, not copies of entries.
type entry struct {
	key   string
	value string
}

// Stats is a read-only-by-value report of current cache counters.
// JSON tags provide stable field names to the frontend.
type Stats struct {
	Capacity  int `json:"capacity"`
	Size      int `json:"size"`
	Hits      int `json:"hits"`
	Misses    int `json:"misses"`
	Evictions int `json:"evictions"`
}

// Cache coordinates a map for average O(1) lookups with a list for
// O(1) recency updates and eviction. A mutex protects BOTH structures
// and the counters so goroutines cannot interleave updates.
// Front = most recently used (MRU); Back = least recently used (LRU).
type Cache struct {
	mu       sync.Mutex
	capacity int

	// Map lookup avoids scanning the linked list to find a key; each value
	// points directly at the element whose position can be moved in O(1).
	items map[string]*list.Element
	// container/list is a doubly linked list, enabling MoveToFront and
	// Remove without shifting elements as a slice-based queue would.
	order *list.List

	hits      int
	misses    int
	evictions int
}

// New creates an empty cache with a fixed capacity.
// New constructs a cache with positive capacity.
// Go's (*Cache, error) return convention expresses success/failure without
// exceptions; callers must check err before using the pointer.
func New(capacity int) (*Cache, error) {
	if capacity <= 0 {
		return nil, errors.New("cache capacity must be positive")
	}

	return &Cache{
		capacity: capacity,
		items:    make(map[string]*list.Element),
		order:    list.New(),
	}, nil
}

// Get retrieves an object and marks it as recently used.
// Get returns (value, found). A miss updates Misses; a hit updates Hits
// and moves the element to the front (most recently used).
// The pointer receiver lets us mutate the same shared Cache instance.
func (c *Cache) Get(key string) (string, bool) {
	// Lock serializes access to shared state. 'defer' guarantees unlock when
	// the method returns, including early returns.
	// IMPORTANT: every public cache operation uses the same lock.
	c.mu.Lock()
	defer c.mu.Unlock()

	element, found := c.items[key]

	if !found {
		c.misses++
		return "", false
	}

	c.hits++
	// A cache HIT changes recency, even though the stored value is unchanged.
	// MoveToFront is O(1) given a pointer to this list element.
	c.order.MoveToFront(element)

	// list.Element.Value is 'any'. The type assertion (*entry) recovers the
	// concrete pointer stored by Put; this assumes we control list contents.
	item := element.Value.(*entry)

	return item.value, true
}

// Put inserts or updates an object in the cache.
// Put updates an existing item or inserts one at MRU position.
// Writes do not increment Hits or Misses; only Get does.
func (c *Cache) Put(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Update an existing object.
	// Map's comma-ok lookup tells us whether to update without increasing
	// size; updating a key also counts as recent use.
	if element, found := c.items[key]; found {
		item := element.Value.(*entry)

		item.value = value
		c.order.MoveToFront(element)
		return
	}

	// Insert a new object at the front.
	item := &entry{
		key:   key,
		value: value,
	}

	// Create a linked-list node first and store its pointer in the map.
	// Both structures must always refer to the same set of keys.
	element := c.order.PushFront(item)
	c.items[key] = element

	// Evict the least recently used object if full.
	// On overflow, evict exactly one LRU node from the list tail, remove
	// its map entry too, and increase Evictions. Keeps Size <= Capacity.
	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		oldestItem := oldest.Value.(*entry)

		delete(c.items, oldestItem.key)
		c.order.Remove(oldest)

		c.evictions++
	}
}

// Snapshot returns a safe copy of cache statistics.
// Snapshot returns a copy while holding the lock so counters and size
// come from one consistent instant. Callers cannot mutate internal state.
func (c *Cache) Snapshot() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()

	return Stats{
		Capacity:  c.capacity,
		Size:      c.order.Len(),
		Hits:      c.hits,
		Misses:    c.misses,
		Evictions: c.evictions,
	}
}

// KeysLRU returns cached keys from least to most recently used.
// KeysLRU returns a NEW slice ordered LRU -> MRU for the UI.
// It never returns pointers into the mutable list, which protects encapsulation.
// Traversing the N cached items is O(N), unlike individual Get/Put.
func (c *Cache) KeysLRU() []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	keys := make([]string, 0, c.order.Len())

	// The back of the list is least recently used.
	// Walk Back-to-Front because the backend keeps MRU at Front, but the
	// visualization displays the next-to-evict entry on the left.
	for element := c.order.Back(); element != nil; element = element.Prev() {

		item := element.Value.(*entry)
		keys = append(keys, item.key)
	}

	return keys
}
