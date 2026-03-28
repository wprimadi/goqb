package goqb

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// cacheEntry holds a cached query result with expiration.
type cacheEntry struct {
	data      interface{}
	expiresAt time.Time
}

// queryCache provides a thread-safe, TTL-based query result cache.
type queryCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
}

// newQueryCache creates a new query cache.
func newQueryCache() *queryCache {
	return &queryCache{
		entries: make(map[string]cacheEntry),
	}
}

// cacheKey generates a deterministic key from the SQL query and arguments.
func cacheKey(query string, args []interface{}) string {
	h := sha256.New()
	h.Write([]byte(query))
	for _, arg := range args {
		h.Write([]byte(fmt.Sprintf("|%v", arg)))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// get retrieves a cached entry if it exists and hasn't expired.
func (c *queryCache) get(key string) (interface{}, bool) {
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expiresAt) {
		// Expired, remove lazily
		c.mu.Lock()
		delete(c.entries, key)
		c.mu.Unlock()
		return nil, false
	}
	return entry.data, true
}

// set stores a value in the cache with the given TTL.
func (c *queryCache) set(key string, data interface{}, ttl time.Duration) {
	c.mu.Lock()
	c.entries[key] = cacheEntry{
		data:      data,
		expiresAt: time.Now().Add(ttl),
	}
	c.mu.Unlock()
}

// invalidate removes a specific key from the cache.
func (c *queryCache) invalidate(key string) {
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
}

// flush removes all entries from the cache.
func (c *queryCache) flush() {
	c.mu.Lock()
	c.entries = make(map[string]cacheEntry)
	c.mu.Unlock()
}

// size returns the number of entries in the cache (including expired).
func (c *queryCache) size() int {
	c.mu.RLock()
	n := len(c.entries)
	c.mu.RUnlock()
	return n
}
