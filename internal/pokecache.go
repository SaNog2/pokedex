package internal

import (
	"sync"
	"time"
)

type Cache struct {
	mu            sync.RWMutex
	expiringAfter time.Duration
	data          map[string]cacheEntry
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		data:          make(map[string]cacheEntry),
		expiringAfter: interval,
	}
	ticker := time.NewTicker(interval)

	go func() {
		for range ticker.C {
			cache.readloop()
		}
	}()
	return cache
}

func (c *Cache) Add(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = cacheEntry{
		val:       data,
		createdAt: time.Now(),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.data[key]
	if !ok {
		return nil, false
	}

	return entry.val, true
}

func (c *Cache) readloop() {
	for key, val := range c.data {
		expiringTime := val.createdAt.Add(c.expiringAfter)
		if time.Now().After(expiringTime) {
			delete(c.data, key)
		}
	}
}
