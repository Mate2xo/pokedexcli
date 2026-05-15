package pokecache

import (
	"errors"
	"testing"
	"time"
)

func TestAddErrors(t *testing.T) {
	cases := map[string]struct {
		key      string
		val      []byte
		expected error
	}{
		"with an empty key": {
			key:      "",
			val:      []byte("naah"),
			expected: errors.New("key cannot be empty"),
		},
	}

	for context, c := range cases {
		t.Run(context, func(t *testing.T) {
			cache := NewCache(5 * time.Second)

			err := cache.Add(c.key, c.val)

			if err == nil {
				t.Fatal("expected an error, but got nil")
			}
		})
	}
}

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := map[string]struct {
		key string
		val []byte
	}{
		"with an URL having no path": {
			key: "https://example.com",
			val: []byte("testdata"),
		},
		"with an URL having a path": {
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
		"with an URL having query params": {
			key: "https://pokeapi.co/api/v2/location-area/?offset=20&limit=20",
			val: []byte("wadadadeng\nwadadadadeng"),
		},
	}

	for context, c := range cases {
		t.Run(context, func(t *testing.T) {
			cache := NewCache(interval)
			cache.Add(c.key, c.val)

			val, ok := cache.Get(c.key)

			if !ok {
				t.Errorf("expected to find key '%s', got nothing", c.key)
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value %v, got %v", c.val, val)
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}
