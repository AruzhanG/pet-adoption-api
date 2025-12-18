package cache

import (
	"sync"
	"time"
)

type item struct {
	val any
	exp int64
}

type Cache struct {
	mu sync.RWMutex
	m  map[string]item
}

func New() *Cache {
	return &Cache{m: make(map[string]item)}
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	it, ok := c.m[key]
	c.mu.RUnlock()
	if !ok || time.Now().Unix() > it.exp {
		return nil, false
	}
	return it.val, true
}

func (c *Cache) Set(key string, val any, ttl time.Duration) {
	c.mu.Lock()
	c.m[key] = item{val: val, exp: time.Now().Add(ttl).Unix()}
	c.mu.Unlock()
}
