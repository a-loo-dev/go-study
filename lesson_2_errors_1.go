package main

import "fmt"

func handle() error {
    return fmt.Errorf("ошибка")
}

func main() {
    fmt.Println(handle())
}