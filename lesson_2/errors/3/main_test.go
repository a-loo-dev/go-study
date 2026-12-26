package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestDistribution(t *testing.T) {
	var counts [3]int
	for n := range 10 {
		err := requestError(n)
		switch {
		case errors.Is(err, TimeoutError):
			counts[0]++
		case errors.Is(err, ErrNotFound):
			counts[1]++
		default:
			counts[2]++
		}
	}
	if counts != [3]int{5, 3, 2} {
		t.Fatal(counts)
	}
}
func ExampleProcessError() {
	ProcessError(fmt.Errorf("контекст: %w", requestError(0)))
	ProcessError(requestError(5))
	ProcessError(requestError(8))
	// Output:
	// Требуется повторная попытка
	// Ресурс не найден
	// Неизвестная ошибка
}
