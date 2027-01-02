package main

func main() {

	naturals := make(chan int)
	squares := make(chan int)

	go func() {
		defer close(naturals)
		for i:=1; i<=10; i++ {
			naturals <- i
		}
	}()

	go func() {
		defer close(squares)
		for val := range naturals {
			squares <- val * val
		}
	}()

	for val := range squares {
		println(val)
	}
}
