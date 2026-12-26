package main

import "testing"

func TestSafeDivide(t *testing.T) {
	if SafeDivide(10, 2) != 5 || SafeDivide(10, 0) != 0 || SafeDivide(-7, 2) != -3 {
		t.Fatal("неверный результат деления")
	}
}
