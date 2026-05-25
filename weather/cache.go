package weather

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

const cacheFile = "/tmp/entryway-weather-cache.json"

type cacheEntry struct {
	Data      []DailyWeather `json:"data"`
	FetchedAt time.Time      `json:"fetched_at"`
}

// Cache wraps Fetch with a 2-layer (memory + file) cache.
type Cache struct {
	mu  sync.Mutex
	mem *cacheEntry
	ttl time.Duration
	lat float64
	lon float64
	tz  string
}

func NewCache(lat, lon float64, tz string, ttl time.Duration) *Cache {
	return &Cache{lat: lat, lon: lon, tz: tz, ttl: ttl}
}

// Get returns cached weather data if fresh, otherwise fetches from the API.
// On fetch error, returns stale data if available, plus offline=true.
func (c *Cache) Get() (data []DailyWeather, offline bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 1. Check memory cache
	if c.mem != nil && time.Since(c.mem.FetchedAt) < c.ttl {
		return c.mem.Data, false, nil
	}

	// 2. Try fetching fresh data
	fresh, fetchErr := Fetch(c.lat, c.lon, c.tz)
	if fetchErr == nil {
		entry := &cacheEntry{Data: fresh, FetchedAt: time.Now()}
		c.mem = entry
		_ = c.saveFile(entry)
		return fresh, false, nil
	}

	// 3. Fetch failed – use memory cache (stale)
	if c.mem != nil {
		return c.mem.Data, true, nil
	}

	// 4. Try file cache
	if entry, err := c.loadFile(); err == nil {
		c.mem = entry
		return entry.Data, true, nil
	}

	// 5. Nothing available
	return nil, true, fetchErr
}

func (c *Cache) saveFile(entry *cacheEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	return os.WriteFile(cacheFile, data, 0600)
}

func (c *Cache) loadFile() (*cacheEntry, error) {
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return nil, err
	}
	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, err
	}
	return &entry, nil
}
