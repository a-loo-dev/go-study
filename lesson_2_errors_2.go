package main

import "errors"

func SimpleError() error {
    return errors.New("простая ошибка")
}

func FormattedError(age int) error {
    return fmt.Errorf("ошибка: возраст %d недопустим", age)
}

type MyError struct {
    Code int
    Msg  string
}

func (e MyError) Error() string {
    return fmt.Sprintf("%d: %s", e.Code, e.Msg)
}

func StructError() error {
    return MyError{
        Code: 404,
        Msg: "не найдено",
    }
}