package main

import (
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
