package main

import (
	"sync"
	"fmt"
)

func Parse(in <-chan string) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)

		for value := range in {
			out <- "parsed - " + value
		}
	}()

	return out
}

func Split(in <-chan string, n int) []<-chan string {
	if n <= 0 {
		return nil
	}

	outputs := make([]chan string, n)
	readOnly := make([]<-chan string, n)

	for i := range outputs {
	    outputs[i] = make(chan string)
	    readOnly[i] = outputs[i]
	}

	go func() {
		defer func() {
			for i := range outputs {
			    close(outputs[i])
			}
		}()	
		var index int
		for val := range in {
			outputs[index] <- val
			index = (index + 1) % n
		}
	}()

	return readOnly
}

func Send(inputs []<-chan string) <-chan string {
	out := make(chan string)

	var wg sync.WaitGroup

	for _, ch := range inputs {
		wg.Add(1)
		go func () {
			defer wg.Done()
			for val := range ch {
				out <- "sent - " + val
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
	stringsCh := make(chan string)

	go func() {
		defer close(stringsCh)
		stringsCh <- "sdfgdgfhngn"
		stringsCh <- "thyyujuyj"
		stringsCh <- "rtretrty"
		stringsCh <- "wdervrtgtg"
		stringsCh <- "cvbcvbc"
	}()


	parsed := Parse(stringsCh)
	split := Split(parsed, 3)
	result := Send(split)

	for val := range result {
		fmt.Println(val)
	}
}
