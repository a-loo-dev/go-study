package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type item struct {
	value     any
	expiresAt time.Time
}

type ObjectCache struct {
	mu   sync.RWMutex
	data map[string]item
	ttl  time.Duration
	once sync.Once
	done chan struct{}
	wg sync.WaitGroup
}

var jsonPool = sync.Pool{
	New: func() any {
		return &bytes.Buffer{}
	},
}

func NewObjectCache(ttl time.Duration) *ObjectCache {
	oc := &ObjectCache{
		ttl:  ttl,
		data: make(map[string]item),
		done: make(chan struct{}),
	}

	oc.wg.Add(1)
	go oc.cleanup()

	return oc
}

func (c *ObjectCache) Close() {
    c.once.Do(func () {
    	close(c.done)
    	c.wg.Wait()
    })
}

func (c *ObjectCache) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry := item{
		value:     value,
		expiresAt: time.Now().Add(c.ttl),
	}

	c.data[key] = entry
}

func (c *ObjectCache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entryItem, ok := c.data[key]

	if ok && time.Now().Before(entryItem.expiresAt) {
		return entryItem.value, ok
	}

	return nil, false
}

func (c *ObjectCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.data, key)
}

func (c *ObjectCache) cleanup() {
	defer c.wg.Done()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
			case <-c.done:
				return 
			case t := <- ticker.C:
				c.mu.Lock()
				for k, v := range c.data {
					if t.After(v.expiresAt) {
						delete(c.data, k)
					}
				}
				c.mu.Unlock()
		}
	}
}

func (c *ObjectCache) ToJSON() ([]byte, error) {
	c.mu.RLock()

	tm := make(map[string]any)
	t := time.Now()

	for k, v := range c.data {
		if t.Before(v.expiresAt) {
			tm[k] = v.value
		}
	}

	c.mu.RUnlock()

	buf := jsonPool.Get().(*bytes.Buffer)

	defer jsonPool.Put(buf)
	defer buf.Reset()

	err := json.NewEncoder(buf).Encode(tm)

	if err != nil {
		return nil, err
	}

	result := make([]byte, buf.Len())
	copy(result, buf.Bytes())

	return result, nil
}

func main() {
	cache := NewObjectCache(5 * time.Second)
	defer cache.Close()
	cache.Set("user:1", map[string]string{"name": "Alice", "role": "admin"})
	cache.Set("user:2", map[string]string{"name": "Bob", "role": "user"})

	if user, found := cache.Get("user:1"); found {
		fmt.Println("Найден:", user)
	}

	jsonData, err := cache.ToJSON()
	if err != nil {
		fmt.Println("Ошибка сериализации:", err)
		return
	}
	fmt.Println("Кэш в JSON:", string(jsonData))

	time.Sleep(6 * time.Second)
	_, found := cache.Get("user:1")
	fmt.Println("После TTL, user:1 найден?", found)
}
