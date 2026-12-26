package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type entry struct {
	value   any
	expires time.Time
	timer   *time.Timer
}

func (e *entry) active(now time.Time) bool {
	return e.expires.IsZero() || now.Before(e.expires)
}

type Cache struct {
	mu    sync.RWMutex
	items map[string]*entry
}

func NewCache() *Cache { return &Cache{items: make(map[string]*entry)} }

// Нулевой или отрицательный TTL означает хранение без ограничения времени.
func (c *Cache) Set(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deleteLocked(key)
	e := &entry{value: value}
	c.items[key] = e
	if ttl > 0 {
		e.expires = time.Now().Add(ttl)
		e.timer = time.AfterFunc(ttl, func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			// Старый таймер мог запуститься до перезаписи ключа.
			if c.items[key] == e {
				delete(c.items, key)
			}
		})
	}
}
func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.items[key]
	if !ok || !e.active(time.Now()) {
		return nil, false
	}
	return e.value, true
}
func (c *Cache) Exists(key string) bool { _, ok := c.Get(key); return ok }

func (c *Cache) deleteLocked(key string) {
	if e := c.items[key]; e != nil && e.timer != nil {
		e.timer.Stop()
	}
	delete(c.items, key)
}
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deleteLocked(key)
}
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key := range c.items {
		c.deleteLocked(key)
	}
}
func (c *Cache) ToJSON() ([]byte, error) {
	c.mu.RLock()
	now := time.Now()
	data := make(map[string]any, len(c.items))
	for key, e := range c.items {
		if e.active(now) {
			data[key] = e.value
		}
	}
	c.mu.RUnlock()
	return json.Marshal(data)
}
func (c *Cache) GetAs[T any](key string) (T, error) {
	var zero T
	value, ok := c.Get(key)
	if !ok {
		return zero, fmt.Errorf("ключ %q не найден", key)
	}
	result, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("ключ %q: получен тип %T, ожидался %T", key, value, zero)
	}
	return result, nil
}

type User struct{ Name string }

func main() {
	cache := NewCache()
	cache.Set("user", User{Name: "Alice"}, time.Hour)
	cache.Set("temp_data", 42, time.Minute)
	data, err := cache.ToJSON()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))
	cache.Clear()
	fmt.Println("Exists (user):", cache.Exists("user"))
}
