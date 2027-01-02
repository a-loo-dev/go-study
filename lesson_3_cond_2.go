package main

import (
	"sync"
	"fmt"
	"time"
)

type Restaurant struct {
	mu        sync.Mutex
	available *sync.Cond
	free      int // Количество свободных столиков.
	nextTicket int
	serving    int
}

func NewRestaurant(tables int) *Restaurant {
	r := &Restaurant{
		free: tables,
	}

	r.available = sync.NewCond(&r.mu)

	return r
}

func (r *Restaurant) OccupyTable() {
	r.mu.Lock()
	turnNumber := r.nextTicket
	r.nextTicket++
	defer r.mu.Unlock()
	for r.free == 0 || r.serving != turnNumber {
		r.available.Wait()
	}

	r.free--
	r.serving++
	r.available.Broadcast()
}

func (r *Restaurant) ReleaseTable() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.free++
	r.available.Broadcast()
}

func main() {
	r := NewRestaurant(5)
	var wg sync.WaitGroup

	for i:=1; i<=10; i++ {
		wg.Add(1)
		go func () {
			defer wg.Done()
			fmt.Printf("пришёл посетитель %d \n", i)
			r.OccupyTable()
			defer r.ReleaseTable()
			time.Sleep(2*time.Second)
			fmt.Printf("ушёл посетитель %d \n", i)
		}()
	}

	wg.Wait()
}







