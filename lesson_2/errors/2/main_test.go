package main

import (
	"errors"
	"testing"
)

func TestErrors(t *testing.T) {
	if SimpleError().Error() != "простая ошибка" {
		t.Fatal(SimpleError())
	}
	err := FormattedError(-2)
	if !errors.Is(err, ErrInvalidAge) || err.Error() != "ошибка: возраст -2 недопустим" {
		t.Fatal(err)
	}
	if StructError() != (MyError{Code: 404, Msg: "не найдено"}) {
		t.Fatal(StructError())
	}
}
