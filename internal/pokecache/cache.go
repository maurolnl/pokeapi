package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cache    map[string]cacheEntry
	duration time.Duration
	mu       *sync.RWMutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(duration time.Duration) Cache {
	cache := Cache{
		cache:    map[string]cacheEntry{},
		duration: duration,
		mu:       &sync.RWMutex{},
	}

	cache.readLoop()

	return cache
}

func (c Cache) Add(cacheKey string, val []byte) {
	c.cache[cacheKey] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c Cache) Get(cacheEntry string) ([]byte, bool) {
	entry, exists := c.cache[cacheEntry]

	return entry.val, exists
}

func (c Cache) readLoop() {
	ticker := time.NewTicker(c.duration)

	go func() {
		for range ticker.C {
			c.cleanCache()
		}
	}()
}

func (c Cache) cleanCache() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for cacheKey, entry := range c.cache {
		now := time.Now()
		staleTime := entry.createdAt.Add(c.duration)
		isStale := staleTime.Before(now)

		if isStale {
			delete(c.cache, cacheKey)
		}
	}
}
