package main

import (
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCache(t *testing.T) {
	t.Parallel()

	cache := NewCache()

	cache.Set("key", "value1")
	value, ok := cache.Get("key")

	assert.True(t, ok)
	assert.Equal(t, "value1", value.(string))

	value, ok = cache.Get("no_key")
	assert.False(t, ok)
}

func TestCacheConcurrency(t *testing.T) {
	t.Parallel()

	wg := sync.WaitGroup{}
	cache := NewCache()

	for i := range 1000 {
		wg.Go(func() {
			key := strconv.Itoa(i)
			cache.Set(key, i)
		})
	}

	for i := range 1000 {
		value, ok := cache.Get(strconv.Itoa(i))
		assert.True(t, ok)
		assert.Equal(t, i, value)
	}
}
