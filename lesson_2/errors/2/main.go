package main

import (
	"errors"
	"fmt"
)

func SimpleError() error { return errors.New("простая ошибка") }

var ErrInvalidAge = errors.New("недопустим")

func FormattedError(age int) error {
	return fmt.Errorf("ошибка: возраст %d %w", age, ErrInvalidAge)
}

type MyError struct {
	Code int
	Msg  string
}

func (e MyError) Error() string { return fmt.Sprintf("%d: %s", e.Code, e.Msg) }
func StructError() error        { return MyError{Code: 404, Msg: "не найдено"} }

func main() {
	fmt.Println(SimpleError())
	err := FormattedError(-1)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrInvalidAge))
	fmt.Println(StructError())
}
