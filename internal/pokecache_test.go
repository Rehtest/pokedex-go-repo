package pokecache_test

import (
	"testing"
	"time"

	pokecache "github.com/Rehtest/pokedex/internal"
)

func TestCache(t *testing.T) {
	cache := pokecache.NewCache(100 * time.Millisecond) // short TTL for testing

	// Add entry
	key := "testKey"
	val := []byte("testValue")
	cache.Add(key, val)

	// Should retrieve immediately
	got, found := cache.Get(key)
	if !found {
		t.Errorf("expected to find key '%s' in cache", key)
	}
	if string(got) != string(val) {
		t.Errorf("expected value '%s', got '%s'", string(val), string(got))
	}

	// Wait for TTL to expire
	time.Sleep(150 * time.Millisecond)

	// Should no longer find it
	_, found = cache.Get(key)
	if found {
		t.Errorf("expected key '%s' to expire, but it was still found", key)
	}
}
