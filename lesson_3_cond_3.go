package main

import (
	"sync"
	"fmt"
	"time"
)

// Connection имитирует подключение к базе данных.
type Connection struct {
	ID int
}

type ConnectionPool struct {
	mu        sync.Mutex
	available *sync.Cond
	free      []*Connection
}

func NewConnectionPool(size int) *ConnectionPool {
	if size <=0 {
		panic("такое сюда нельзя передавать")
	}

	cp := &ConnectionPool{}
	cp.available = sync.NewCond(&cp.mu)
	cp.free = make([]*Connection, 0, size)

	for i:=0; i<size; i++ {
		c := &Connection{
			ID: i,
		}
		cp.free = append(cp.free, c)
	}

	return cp
}

func (p *ConnectionPool) Get() *Connection {
	p.mu.Lock()
	defer p.mu.Unlock()
	for len(p.free) == 0 {
		p.available.Wait()
	}

	freeConn := p.free[len(p.free)-1]
	p.free[len(p.free)-1] = nil
	p.free = p.free[:len(p.free)-1]

	return freeConn
}

func (p *ConnectionPool) Release(conn *Connection) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.free = append(p.free,conn)

	p.available.Signal()
}

func main() {
	p := NewConnectionPool(3)
	var wg sync.WaitGroup

	for id:=1; id<=10; id++ {
		wg.Add(1)
		go func (){
			defer wg.Done()
			c := p.Get()
			defer p.Release(c)
			fmt.Printf("Горутина %d получила подключение %d\n", id, c.ID)
			time.Sleep(2*time.Second)
			fmt.Printf("Горутина %d завершает работу с соединением %d\n", id, c.ID)
		}()
	}

	wg.Wait()
}
