// Fixed-size stack implementation.
//
// Internal state:
//   pointer is the top index (-1 means empty).
//   data stores the stack values.
//
// Usage:
//
//   s := StackInit(10)
//   s.Push(10)
//   value, ok := s.Peek()
//   s.Pop()
//
// StackInit is required. A zero-value Stack or a nil *Stack is not initialized
// and should not be used.
// Push and Pop report whether the operation succeeded.
// Peek reports the top value and whether the stack is non-empty.

package main

// Stack is a fixed-size stack. Create one with StackInit.
type Stack struct {
	pointer int64
	data    []int
}

func (self *Stack) Push(value int) bool {
	if len(self.data) == int(self.pointer)+1 {
		return false
	}
	self.pointer += 1
	self.data[self.pointer] = value
	return true
}

func (self *Stack) Pop() bool {
	if self.pointer == -1 {
		return false
	}
	self.data[self.pointer] = -1 //set bit
	self.pointer -= 1
	return true
}

func (self *Stack) Peek() (int, bool) {
	if self.pointer == -1 {
		return -1, false
	}
	return self.data[self.pointer], true
}

// StackInit creates an empty stack with fixed capacity.
// 
//func StackInit(size uint) *Stack
//
func StackInit(size uint) *Stack {
	return &Stack{
		pointer: -1,
		data:    make([]int, size),
	}
}
