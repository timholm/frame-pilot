package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"
)

// Store is a thread-safe in-memory cache with optional TTL eviction.
type Store struct {
	mu       sync.RWMutex
	items    map[string]*entry
	maxItems int
	ttl      time.Duration
}

type entry struct {
	value     []byte
	expiresAt time.Time
}

// New creates a new cache Store. maxItems <= 0 means unlimited.
func New(maxItems int, ttl time.Duration) *Store {
	s := &Store{
		items:    make(map[string]*entry),
		maxItems: maxItems,
		ttl:      ttl,
	}
	// Start background eviction goroutine.
	go s.evictLoop()
	return s
}

// Set stores a value under the given key.
func (s *Store) Set(key string, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.maxItems > 0 && len(s.items) >= s.maxItems {
		s.evictOldest()
	}

	exp := time.Time{}
	if s.ttl > 0 {
		exp = time.Now().Add(s.ttl)
	}
	s.items[key] = &entry{value: b, expiresAt: exp}
	return nil
}

// Get retrieves a value. Returns false if not found or expired.
func (s *Store) Get(key string, dest any) bool {
	s.mu.RLock()
	e, ok := s.items[key]
	s.mu.RUnlock()
	if !ok {
		return false
	}
	if !e.expiresAt.IsZero() && time.Now().After(e.expiresAt) {
		s.mu.Lock()
		delete(s.items, key)
		s.mu.Unlock()
		return false
	}
	return json.Unmarshal(e.value, dest) == nil
}

// Delete removes a key.
func (s *Store) Delete(key string) {
	s.mu.Lock()
	delete(s.items, key)
	s.mu.Unlock()
}

// Len returns the number of items currently in the cache.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}

// HashKey produces a deterministic cache key from arbitrary inputs.
func HashKey(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0}) // separator
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

func (s *Store) evictOldest() {
	// Simple strategy: delete the first expired item found, or any item if none expired.
	now := time.Now()
	for k, e := range s.items {
		if !e.expiresAt.IsZero() && now.After(e.expiresAt) {
			delete(s.items, k)
			return
		}
	}
	// No expired item found; delete an arbitrary item.
	for k := range s.items {
		delete(s.items, k)
		return
	}
}

func (s *Store) evictLoop() {
	if s.ttl <= 0 {
		return
	}
	ticker := time.NewTicker(s.ttl / 2)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for k, e := range s.items {
			if !e.expiresAt.IsZero() && now.After(e.expiresAt) {
				delete(s.items, k)
			}
		}
		s.mu.Unlock()
	}
}
