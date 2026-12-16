package main

import "testing"

func TestFunc2(t *testing.T) {
	got := func2()
	if got == nil {
		t.Fatal("венулся nil")
	}

	want := 0

	if got.MyInt != want {
		t.Errorf("получили %d, ожидали %d", got.MyInt, want)
	}
}