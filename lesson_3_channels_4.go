package main

import (
	"sync"
)

func mergeChannels(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, ch := range channels {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for val := range ch {
				out <- val
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func main() {
	a := make(chan int)
	b := make(chan int)
	c := make(chan int)

	go func() {
		a <- 1
		a <- 2
		a <- 3
		close(a)
	}()

	go func() {
		b <- 4
		b <- 5
		b <- 6
		close(b)
	}()

	go func() {
		c <- 7
		c <- 8
		c <- 9
		close(c)
	}()

	outChannel := mergeChannels(a,b,c)

	for val := range outChannel {
		println(val)
	}
}
