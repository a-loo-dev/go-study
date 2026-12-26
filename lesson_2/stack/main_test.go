package main

import "testing"

func TestStack(t *testing.T) {
	s := NewStack[int]()
	if v, ok := s.Peek(); ok || v != 0 {
		t.Fatal(v, ok)
	}
	s.Push(0)
	s.Push(7)
	if v, ok := s.Peek(); !ok || v != 7 {
		t.Fatal(v, ok)
	}
	for _, want := range []int{7, 0} {
		if v, ok := s.Pop(); !ok || v != want {
			t.Fatal(v, ok)
		}
	}
	if v, ok := s.Pop(); ok || v != 0 || !s.IsEmpty() {
		t.Fatal(v, ok)
	}
}
