package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entry map[string]cacheEntry
	mu sync.Mutex
}

type cacheEntry struct{
	createdAt time.Time
	val []byte
}
func NewCache (interval time.Duration)*Cache{

	c:= &Cache{
		entry: make(map[string]cacheEntry),
	}

	go c.reapLoop(interval)

	return c

}
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entry[key] = cacheEntry{ createdAt: time.Now(),
	val: val,}
}
func (c *Cache) Get(key string)([]byte, bool){
	c.mu.Lock()
	defer c.mu.Unlock()
	data, ok:= c.entry[key]
	if ok != true{
		return nil, false
	}
	return data.val, true
}

func (c *Cache) reapLoop(interval time.Duration){
	ticker:= time.NewTicker(interval)
	for range ticker.C{
		c.mu.Lock()
		for key, entry := range c.entry{
			if time.Since(entry.createdAt) > interval{
				delete(c.entry, key)
			}
		}
		c.mu.Unlock()
	}

}
