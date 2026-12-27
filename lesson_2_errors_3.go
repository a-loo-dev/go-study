package main

import (
    "errors"
    "math/rand/v2"
    "fmt"
)

var (
    ErrNotFound  = errors.New("ресурс не найден")
    TimeoutError = errors.New("таймаут операции")
)

func ProcessError(err error) {
    switch {
        case errors.Is(err, ErrNotFound):
            fmt.Println("Ресурс не найден")

        case errors.Is(err, TimeoutError):
            fmt.Println("Требуется повторная попытка")

        default:
            fmt.Println("Неизвестная ошибка")
    }
}

func SimulateRequest() error {
    n := rand.IntN(100)

    switch {
        case n < 50:
            return fmt.Errorf("запрос не выполнен: %w", TimeoutError)
        case n < 80:
            return fmt.Errorf("ошибка: %w", ErrNotFound)
        default:
            return errors.New("неизвестная ошибка")
    }
}

func main() {
    err:=SimulateRequest()
    ProcessError(error)
}

