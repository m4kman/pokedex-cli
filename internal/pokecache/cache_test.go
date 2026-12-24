package pokecache

import (
	"testing"
	"time"
)

// assertEntry fails the test if key is missing or holds a different value.
func assertEntry(t *testing.T, c *Cache, key, expected string) {
	t.Helper()

	actual, ok := c.Get(key)
	if !ok {
		t.Errorf("key %q: expected an entry, found none", key)
		return
	}
	if string(actual) != expected {
		t.Errorf("key %q: actual: %q, expected: %q", key, actual, expected)
	}
}

func TestAddGet(t *testing.T) {
	var cache Cache
	cache.NewCache(time.Minute)

	entries := []struct {
		key   string
		value string
	}{
		{key: "https://example.com", value: "testdata"},
		{key: "https://example.com/path", value: "moretestdata"},
		{key: "https://example.com/empty", value: ""},
	}

	// Add everything before reading anything back, so that an entry
	// overwriting another key would be caught.
	for _, e := range entries {
		cache.Add(e.key, []byte(e.value))
	}

	for _, e := range entries {
		t.Run(e.key, func(t *testing.T) {
			assertEntry(t, &cache, e.key, e.value)
		})
	}
}

func TestGetMissingKey(t *testing.T) {
	var cache Cache
	cache.NewCache(time.Minute)
	cache.Add("present", []byte("value"))

	actual, ok := cache.Get("missing")
	if ok {
		t.Errorf("expected no entry, found %q", actual)
	}
	if actual != nil {
		t.Errorf("actual: %q, expected: nil", actual)
	}
}

func TestAddReplacesValue(t *testing.T) {
	var cache Cache
	cache.NewCache(time.Minute)

	cache.Add("replaced", []byte("old"))
	cache.Add("untouched", []byte("same"))
	cache.Add("replaced", []byte("new"))

	assertEntry(t, &cache, "replaced", "new")
	assertEntry(t, &cache, "untouched", "same")
}

func TestFreshEntryIsAvailable(t *testing.T) {
	var cache Cache
	cache.NewCache(200 * time.Millisecond)

	cache.Add("fresh", []byte("value"))
	time.Sleep(50 * time.Millisecond) // well within the interval

	assertEntry(t, &cache, "fresh", "value")
}

func TestReapDeletesOnlyOldEntries(t *testing.T) {
	const interval = 200 * time.Millisecond

	var cache Cache
	cache.NewCache(interval) // ticks at 200ms, 400ms, 600ms...

	cache.Add("old", []byte("old value"))

	time.Sleep(300 * time.Millisecond)
	cache.Add("fresh", []byte("fresh value"))

	// At the 400ms tick, "old" is about 400ms old and "fresh" about 100ms.
	// Check at 500ms, before the next tick.
	time.Sleep(200 * time.Millisecond)

	if val, ok := cache.Get("old"); ok {
		t.Errorf("expected \"old\" to be deleted, found %q", val)
	}
	assertEntry(t, &cache, "fresh", "fresh value")
}
