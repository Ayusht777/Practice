package main

// VarStack is a dynamically sized LIFO stack of integers.
type VarStack struct {
	data []int
}

// Push adds value to the top of the stack and always succeeds.
func (self *VarStack) Push(value int) bool {
	self.data = append(self.data, value)
	return true
}

// Pop removes the top value without returning it.
// It reports false when the stack is empty.
func (self *VarStack) Pop() bool {
	if len(self.data) == 0 {
		return false
	}
	length := len(self.data)
	self.data = self.data[:length-1]
	return true
}

// Peek returns the top value without removing it.
// It reports false when the stack is empty.
func (s *VarStack) Peek() (int, bool) {
	if len(s.data) == 0 {
		return 0, false
	}
	return s.data[len(s.data)-1], true
}

// VarStackInit creates an empty dynamically sized VarStack.
func VarStackInit() *VarStack {
	return &VarStack{}
}
