package main

import "fmt"

func handle() error {
	return fmt.Errorf("не удалось выполнить операцию")
}

func main() {
	if err := handle(); err != nil {
		fmt.Println(err)
	}
}
