package internal

import (
	"sync"
	"time"
)

type CacheEntry struct {
	createdAt time.Time
	val       []byte
}
type Cache struct {
	entries map[string]CacheEntry
	mux     sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{map[string]CacheEntry{}, sync.Mutex{}}
	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.entries[key] = CacheEntry{time.Now(), val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()

	if entry, ok := c.entries[key]; ok {
		return entry.val, true
	}
	return nil, false
}

func (c *Cache) reapLoop(interval time.Duration) {
	timer := time.NewTimer(interval)

	for range timer.C {
		c.mux.Lock()

		for k, v := range c.entries {
			if v.createdAt.Add(interval).Before(time.Now()) {
				delete(c.entries, k)
			}
		}

		c.mux.Unlock()
	}
}
