package main

import (
	"time"
)

func worker() chan int {
	ch := make(chan int)
	go func() {
		time.Sleep(3 * time.Second)
		ch <- 42
	}()
	return ch
}
func main() {
	timeStart := time.Now()
	ch1 := worker()
	ch2 := worker()

	<-ch1
	<-ch2
	
	println(int(time.Since(timeStart).Seconds()))
}
