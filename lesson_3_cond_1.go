package main

import (
	"fmt"
	"sync"
	"time"
)

type BoundedQueue struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	tasks    []any
	capacity int
	closed   bool
}

func NewBoundedQueue(capacity int) *BoundedQueue {
	if capacity <= 0 {
		panic("не надо такое передавать сюда")
	}

	bq := &BoundedQueue{
		tasks:    make([]any, 0, capacity),
		capacity: capacity,
	}
	bq.notEmpty = sync.NewCond(&bq.mu)
	bq.notFull = sync.NewCond(&bq.mu)
	return bq
}

func (q *BoundedQueue) Put(task any) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.tasks) == q.capacity && !q.closed {
		q.notFull.Wait()
	}

	if q.closed {
		return
	}

	q.tasks = append(q.tasks, task)

	q.notEmpty.Signal()
}

func (q *BoundedQueue) Get() any {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.tasks) == 0 && !q.closed {
		q.notEmpty.Wait()
	}

	if q.closed && len(q.tasks) == 0 {
		return nil
	}

	task := q.tasks[0]
	q.tasks[0] = nil
	q.tasks = q.tasks[1:]

	q.notFull.Signal()

	return task
}

func (q *BoundedQueue) Shutdown() {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.closed = true
	q.notEmpty.Broadcast()
	q.notFull.Broadcast()
}

func main() {
	var producerWG sync.WaitGroup
	var consumerWG sync.WaitGroup

	q := NewBoundedQueue(3)

	for id := 1; id <= 2; id++ {
		producerWG.Add(1)
		go func() {
			defer producerWG.Done()
			for i := 0; i <= 4; i++ {
				task := fmt.Sprintf("Producer %d: Task %d", id, i)
				q.Put(task)
			}
		}()
	}

	for id := 1; id <= 3; id++ {
		consumerWG.Add(1)
		go func() {
			defer consumerWG.Done()
			for {
				task := q.Get()
				if task == nil {
					return
				}
				fmt.Println(task.(string))
				time.Sleep(500 * time.Millisecond)
			}
		}()
	}

	producerWG.Wait()
	q.Shutdown()
	consumerWG.Wait()
}
