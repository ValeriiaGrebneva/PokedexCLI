package cacheAll

import (
	"sync"
	"time"
)

type CacheEntry struct {
	CreatedAt time.Time
	Val       []byte
}

type Cache struct {
	MapCache map[string]CacheEntry
	Mux      sync.Mutex
}

func NewCache(interval time.Duration) Cache {
	var cache Cache
	cache.MapCache = map[string]CacheEntry{}
	cache.Mux = sync.Mutex{}
	go cache.reapLoop(interval)
	return cache
}

func (cache Cache) Add(key string, val []byte) {
	var entry = CacheEntry{
		CreatedAt: time.Now(),
		Val:       val,
	}

	cache.Mux.Lock()
	cache.MapCache[key] = entry
	cache.Mux.Unlock()
}

func (cache Cache) Get(key string) ([]byte, bool) {
	cache.Mux.Lock()
	defer cache.Mux.Unlock()

	entry, exists := cache.MapCache[key]
	if exists {
		return entry.Val, true
	} else {
		return nil, false
	}
}

func (cache Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		cache.Mux.Lock()
		for key, value := range cache.MapCache {
			nowTime := time.Now()
			if nowTime.Sub(value.CreatedAt) > interval {
				delete(cache.MapCache, key)
			}
		}
		cache.Mux.Unlock()
	}
}
