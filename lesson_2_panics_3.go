package main

import "fmt"

func Level1() {
	defer func() {
		if v := recover(); v != nil {
			fmt.Println("Паника обработана на уровне 1:", v)
		}
	}()
	Level2()
}

func Level2() {
	defer fmt.Println("Завершаем Level2")
	Level3()
}

func Level3() { panic("ошибка в Level3") }

func main() { Level1() }
