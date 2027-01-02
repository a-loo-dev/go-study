package main

import (
	"fmt"
	"math/rand"
	"sync"
)

func main() {
	alreadyStored := make(map[int]struct{})
	capacity := 1000
	doubles := make([]int, 0, capacity)
	for i := 0; i < capacity; i++ {
		doubles = append(doubles, rand.Intn(10))
	}
	uniqueIDs := make(chan int, capacity)
	wg := sync.WaitGroup{}
	var mu sync.Mutex
	for i := 0; i < capacity; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			//нужна блокировка, иначе будет гонка данных 
			//и возможно дублирование значений в канале
			mu.Lock()
			if _, ok := alreadyStored[doubles[i]]; !ok {
				alreadyStored[doubles[i]] = struct{}{}
				uniqueIDs <- doubles[i]
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	//закрыл канал, иначе получим дедлок на следующий фо рендж
	close(uniqueIDs)
	for val := range uniqueIDs {
		fmt.Println(val)
	}
	//убрал ненужный принтлн, который выводил адрес канала (или так было задумано?)
}
