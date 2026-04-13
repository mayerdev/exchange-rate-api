package cache

import (
	"encoding/json"
	"os"
	"time"
)

type entry struct {
	FetchedAt time.Time          `json:"fetched_at"`
	Rates     map[string]float64 `json:"rates"`
}

type Cache struct {
	filePath string
	ttl      time.Duration
}

func NewCache(filePath string, ttl time.Duration) *Cache {
	return &Cache{filePath: filePath, ttl: ttl}
}

func (c *Cache) Load() (map[string]float64, error) {
	data, err := os.ReadFile(c.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}

		return nil, err
	}

	var e entry
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, nil
	}

	if time.Since(e.FetchedAt) > c.ttl {
		return nil, nil
	}

	return e.Rates, nil
}

func (c *Cache) Save(rates map[string]float64) error {
	e := entry{
		FetchedAt: time.Now().UTC(),
		Rates:     rates,
	}

	data, err := json.Marshal(e)
	if err != nil {
		return err
	}

	return os.WriteFile(c.filePath, data, 0644)
}
