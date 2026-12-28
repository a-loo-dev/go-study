package main

import (
	"flag"
	"fmt"
)

func CausePanic() { panic("что-то пошло не так!") }

func HandlePanic() {
	defer func() {
		if v := recover(); v != nil {
			fmt.Println("Паника перехвачена:", v)
		}
	}()
	CausePanic()
}

func main() {
	direct := flag.Bool("direct", false, "вызвать панику без перехвата")
	flag.Parse()
	if *direct {
		CausePanic()
	}
	HandlePanic()
	fmt.Println("Программа продолжает работу")
}
