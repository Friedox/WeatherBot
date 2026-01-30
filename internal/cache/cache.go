package cache

import (
	"strings"
	"time"

	gocache "github.com/patrickmn/go-cache"
	"github.com/weatherdrop/bot/internal/weather"
)

type Cache struct {
	store *gocache.Cache
}

func New(ttl time.Duration) *Cache {
	return &Cache{
		store: gocache.New(ttl, ttl+5*time.Minute),
	}
}

func (c *Cache) Get(city string) (*weather.WeatherData, bool) {
	key := strings.ToLower(strings.TrimSpace(city))
	if data, found := c.store.Get(key); found {
		return data.(*weather.WeatherData), true
	}
	return nil, false
}

func (c *Cache) Set(city string, data *weather.WeatherData) {
	key := strings.ToLower(strings.TrimSpace(city))
	c.store.Set(key, data, gocache.DefaultExpiration)
}

