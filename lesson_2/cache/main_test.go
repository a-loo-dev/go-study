package main

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestExpiration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache()
		c.Set("a", 1, time.Second)
		c.Set("b", 2, time.Second)
		c.Set("b", 3, 2*time.Second)
		time.Sleep(time.Second)
		synctest.Wait()
		if c.Exists("a") || c.items["a"] != nil {
			t.Fatal("ключ a не удалён")
		}
		if v, err := c.GetAs[int]("b"); err != nil || v != 3 {
			t.Fatal(v, err)
		}
		data, err := c.ToJSON()
		if err != nil || string(data) != `{"b":3}` {
			t.Fatal(string(data), err)
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if c.Exists("b") {
			t.Fatal("ключ b просрочен")
		}
	})
}

func TestCache(t *testing.T) {
	c := NewCache()
	c.Set("user", User{"Alice"}, 0)
	if _, err := c.GetAs[string]("user"); err == nil {
		t.Error("ожидалась ошибка типа")
	}
	c.Delete("user")
	if _, err := c.GetAs[User]("user"); err == nil {
		t.Error("ключ удалён")
	}
	c.Set("bad", func() {}, 0)
	if _, err := c.ToJSON(); err == nil {
		t.Error("функцию нельзя сериализовать")
	}
	c.Clear()
	if c.Exists("bad") {
		t.Fatal("кэш не очищен")
	}
}

func TestConcurrent(t *testing.T) {
	c := NewCache()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				c.Set("key", 42, time.Millisecond)
				c.Get("key")
				c.ToJSON()
				c.Delete("key")
				c.Clear()
			}
		})
	}
	wg.Wait()
}
