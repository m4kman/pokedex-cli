package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	data map[string]cacheEntry
	mu   sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func (c *Cache) NewCache(interval time.Duration) {
	c.data = make(map[string]cacheEntry)

	tick := time.NewTicker(interval)

	go c.reapLoop(interval, tick)
}

func (c *Cache) Add(k string, v []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[k] = cacheEntry{
		createdAt: time.Now(),
		val:       v,
	}
}

func (c *Cache) Get(k string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if entry, ok := c.data[k]; ok {
		return entry.val, true
	}

	return nil, false
}

func (c *Cache) reapLoop(interval time.Duration, tick *time.Ticker) {
	for range tick.C {
		c.mu.Lock()
		for k, entry := range c.data {
			duration := time.Since(entry.createdAt)
			if duration >= interval {
				delete(c.data, k)
			}
		}
		c.mu.Unlock()
	}
}
