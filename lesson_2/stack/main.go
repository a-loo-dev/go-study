package main

import "fmt"

type Stack[T any] struct{ elements []T }

func NewStack[T any]() *Stack[T]  { return &Stack[T]{} }
func (s *Stack[T]) IsEmpty() bool { return len(s.elements) == 0 }
func (s *Stack[T]) Push(value T)  { s.elements = append(s.elements, value) }
func (s *Stack[T]) Peek() (T, bool) {
	if s.IsEmpty() {
		var zero T
		return zero, false
	}
	return s.elements[len(s.elements)-1], true
}
func (s *Stack[T]) Pop() (T, bool) {
	value, ok := s.Peek()
	if ok {
		last := len(s.elements) - 1
		// Освобождаем ссылку на удалённый элемент в базовом массиве.
		var zero T
		s.elements[last] = zero
		s.elements = s.elements[:last]
	}
	return value, ok
}
func main() {
	s := NewStack[string]()
	s.Push("первая")
	s.Push("вторая")
	fmt.Println(s.Peek())
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())
	fmt.Println(s.IsEmpty())
}
