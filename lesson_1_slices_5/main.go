package main

type Stacker interface {
	Push(v int)
	Pop() int
}

type stack struct {
	//...
}

func (s *stack) Push(v int) {
	panic("unimplemented")
}

func (s *stack) Pop() int {
	panic("unimplemented")
}

func New() *stack {
	return &stack{}
}