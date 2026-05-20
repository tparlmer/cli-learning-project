package pokecache

import (
	"sync"
	"time"
)

// Maps are not thread-safe in Go
// Must use sync.Mutex to lock access to the map when
// adding, getting entries, or reaping entries
type Cache struct {
	cache map[string]cacheEntry // every usable map needs to be initialized with 'make'
	mu    sync.Mutex            // copying a mutex is a go footgun
}

// Function signatures should describe what a function does
// NewCache returns a new Cache that evicts entries older than the given time interval
// No error in return because function cannot fail (make(map[string]cacheEntry) can't fail. Instantiate struct literal can't fail)
// I can call NewCache in the NewClient constructor (constructor composition)
func NewCache(interval time.Duration) *Cache {
	// call reapLoop here?
	c := &Cache{ // Creates a struct literal and assigns it a memory address
		cache: make(map[string]cacheEntry),
	}
	go c.reapLoop(interval) //goroutine started here
	return c
}

type cacheEntry struct {
	createdAt time.Time // timestamp
	val       []byte    // The data we're caching (byte parsed jason from a single API call?)
}

// Methods
// *Cache is a pointer receiver
// Cache would be a value receiver

// Called inside api.GetPokemonLocations
// URL is the input string, res.body is the val
// Void method - Add does not need a return value because there is no return types in function signature
func (c *Cache) Add(key string, val []byte) {
	//string key is the URL
	c.mu.Lock()
	defer c.mu.Unlock() // will run whenever function returns
	// add API call contents in []byte form to cache map

	// cache assignment logic
	c.cache[key] = cacheEntry{createdAt: time.Now(), val: val}
}

// called inside api.GetPokemonLocations
// retrieves byte string from cache and supplies to api call function
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock() // will run whenever function returns
	// retrieve API call contents from cache map
	// reading a missing key just gives the zero value
	result, ok := c.cache[key]
	return result.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	// creates a channel that will send current time on the channel after each tick
	ticker := time.NewTicker(interval)
	// investigate this ticker.C syntax

	for range ticker.C {
		// First lock the cache for each tick
		c.mu.Lock()

		// val is the cacheEntry here
		// key is string identifying cache entry
		for key, val := range c.cache {
			if time.Now().Sub(val.createdAt) > interval {
				delete(c.cache, key)
			}
		}
		// unlock once cache has been iterated over
		c.mu.Unlock()
	}
}

// reapLoop will need a goroutine
// reapLoop will use time.Ticker
// The algo in plain english:
// Every N seconds, walk through the cache
// For each entry, if it's older than N seconds, delete it
//
// Go idiomatic tool for this is time.NewTicker(interval)
// It givs you a channel that fires a value every interval
// look this up in stdlib docs
// Inside each tick what do you actually do?
// 1. Lock the cache (you're about to mutate it and Add/Get could be running)
// 2. Iterate over c.cache with a range reapLoop
// 3. For each entry, compare `time.Now().Sub(entry.createdAt) against the interval
// 4. if older, `delete(c.cache, key)` - Go's built-in for removing map entries
// 5. Unlock
//
// Does reapLoop need the interval?
// Yes - both for the itcker and for the "how old is too old" check
