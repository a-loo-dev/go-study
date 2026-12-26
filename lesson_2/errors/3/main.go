package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

var (
	ErrNotFound  = errors.New("ресурс не найден")
	TimeoutError = errors.New("таймаут операции")
)

func SimulateRequest() error { return requestError(rand.IntN(10)) }

func requestError(n int) error {
	switch {
	case n < 5:
		return fmt.Errorf("запрос не выполнен: %w", TimeoutError)
	case n < 8:
		return fmt.Errorf("ошибка: %w", ErrNotFound)
	default:
		return errors.New("неизвестная ошибка")
	}
}
func ProcessError(err error) {
	switch {
	case errors.Is(err, TimeoutError):
		fmt.Println("Требуется повторная попытка")
	case errors.Is(err, ErrNotFound):
		fmt.Println("Ресурс не найден")
	default:
		fmt.Println("Неизвестная ошибка")
	}
}
func main() { ProcessError(SimulateRequest()) }
