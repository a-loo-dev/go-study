package main

import "fmt"

func SafeDivide(a, b int) (result int) {
	defer func() {
		if v := recover(); v != nil {
			if v != "деление на ноль" {
				panic(v)
			}
			result = 0
		}
	}()
	if b == 0 {
		panic("деление на ноль")
	}
	return a / b
}

func main() {
	fmt.Println(SafeDivide(10, 2))
	fmt.Println(SafeDivide(10, 0))
}
