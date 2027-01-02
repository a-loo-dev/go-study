package main

import (
	"fmt"
	"time"
	"sync"
)

// Реплика БД (имитация)
func dbReplica(name string, in <-chan int) {
	for data := range in {
		fmt.Printf("Запись в %s: %d\n", name, data)
		time.Sleep(100 * time.Millisecond) // Имитация задержки записи
	}
	fmt.Printf("Реплика %s закрыта\n", name)
}

func main() {
	var wg sync.WaitGroup
	input := make(chan int) // Канал для входящих данных
	replicas := []chan int{ // Реплики БД (каналы)
		make(chan int),
		make(chan int),
		make(chan int),
	}

	go func() {
		for i := 0; i<=100; i++ {
			input <- i
		}
		close(input)
	}()

	for i,ch := range replicas {
		wg.Add(1)
		go func() {
			defer wg.Done();
			name := fmt.Sprintf("Replica-%d", i+1)
			dbReplica(name, ch);
		}()
	}

	for chValue := range input {
		var sendWG sync.WaitGroup
		for _, ch := range replicas {
			sendWG.Add(1)
			go func() {
				defer sendWG.Done()
				ch <- chValue
			}()
		}
		sendWG.Wait()
	}

	for _, ch := range replicas {
		close(ch)
	}

	wg.Wait()
}
