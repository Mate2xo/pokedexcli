// Package pokecache caches responses from the pokeapi package
package pokecache

import (
	"errors"
	"sync"
	"time"
)

type Cache struct {
	Entries map[string]CacheEntry
	mutex   sync.Mutex
	expires time.Duration
}

type CacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(expires time.Duration) *Cache {
	cache := Cache{
		expires: expires,
		Entries: map[string]CacheEntry{},
	}
	go cache.reapLoop()
	return &cache
}

func (c *Cache) Add(key string, val []byte) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.Entries[key] = CacheEntry{
		createdAt: time.Now(),
		val:       val,
	}

	return nil
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	entry, found := c.Entries[key]

	return entry.val, found
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.expires)
	defer ticker.Stop()
	for {
		tick := <-ticker.C
		for key, entry := range c.Entries {
			if entry.createdAt.Before(tick) {
				delete(c.Entries, key)
			}
		}
	}
}
