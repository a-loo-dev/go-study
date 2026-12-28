package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type Item struct {
	value     any
	expiresAt time.Time
}

type Cache struct {
	mu   sync.RWMutex
	data map[string]Item
}

func NewCache() *Cache {
	return &Cache{data: make(map[string]Item)}
}

func (c *Cache) Set(key string, value any, ttl time.Duration) {
    c.mu.Lock()           
    defer c.mu.Unlock()   

    c.data[key] = Item{   
        value:     value,
        expiresAt: time.Now().Add(ttl),
    }

    time.AfterFunc(ttl, func() { 
        c.mu.Lock()             
        defer c.mu.Unlock()     

        item, ok := c.data[key]
        if ok && !time.Now().Before(item.expiresAt) {
            delete(c.data, key)
        }
    })
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.data[key]
	if !ok || !time.Now().Before(item.expiresAt) {
		return nil, false
	}
	return item.value, true
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

func (c *Cache) Exists(key string) bool {
	_, ok := c.Get(key)
	return ok
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.data)
}

func (c *Cache) ToJSON() ([]byte, error) {
	c.mu.RLock()

	now := time.Now()
	values := make(map[string]any, len(c.data))
	for key, item := range c.data {
		if now.Before(item.expiresAt) {
			values[key] = item.value
		}
	}

	c.mu.RUnlock()

	return json.Marshal(values)
}

func (c *Cache) GetAs[T any](key string) (T, error) {
	var zero T

	value, ok := c.Get(key)

	if !ok {
		return zero, fmt.Errorf("ключ отсутствует или просрочен")
	}

	result, ok := value.(T)

	if !ok {
		return zero, fmt.Errorf("указан неверный тип")
	}

	return result, nil
}

func main() {
	cache := NewCache()
	cache.Set("name", "Alex", time.Hour)
	cache.Set("age", 25, time.Minute)
	cache.Set("expired", "просрочено", -time.Second)

	data, err := cache.ToJSON()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))
}
