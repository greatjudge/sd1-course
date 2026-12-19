package main

import "sync"

// Потокобезопасный кеш
type Cache struct {
	data map[string]any
	mu   *sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]any),
		mu:   &sync.RWMutex{},
	}
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	value, ok := c.data[key]
	return value, ok
}

func (c *Cache) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = value
}
