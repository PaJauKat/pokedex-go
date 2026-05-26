package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entries map[string]cacheEntry
	mu      *sync.Mutex
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = cacheEntry{
		createdAt: time.Now(),	
		val: val,
	}
}
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	v,ok := c.entries[key]
	return v.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func () {

		for {
			currentTime := <-ticker.C
			c.mu.Lock()
			tiempoLimite := currentTime.Add(-interval)
			for k, v := range c.entries {
				if v.createdAt.Before(tiempoLimite){
					delete(c.entries, k)
				}
			}
			c.mu.Unlock()
		}
		
	}()
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		entries: make(map[string]cacheEntry),
		mu:      &sync.Mutex{},
	}
	cache.reapLoop(interval)
	return cache
}
