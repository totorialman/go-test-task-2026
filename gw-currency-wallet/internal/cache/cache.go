package cache

import (
	"sync"
	"time"
)

type RatesCache struct {
	mu      sync.RWMutex
	rates   map[string]float64
	updated time.Time
	ttl     time.Duration
}

func NewRatesCache(ttlSeconds int) *RatesCache {
	return &RatesCache{
		rates: make(map[string]float64),
		ttl:   time.Duration(ttlSeconds) * time.Second,
	}
}

func (c *RatesCache) Set(rates map[string]float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rates = rates
	c.updated = time.Now()
}

func (c *RatesCache) Get() (map[string]float64, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if time.Since(c.updated) > c.ttl || len(c.rates) == 0 {
		return nil, false
	}
	result := make(map[string]float64, len(c.rates))
	for k, v := range c.rates {
		result[k] = v
	}
	return result, true
}

func (c *RatesCache) IsFresh() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return time.Since(c.updated) <= c.ttl && len(c.rates) > 0
}