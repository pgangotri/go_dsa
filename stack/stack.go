package stack

// See PROBLEMS.md for stack-based interview questions

type Stack struct {
	items    []int
	capacity int32
}

// Push adds an item to the stack
// Time Complexity: O(1)
// Space Complexity: O(1)
func (s *Stack) Push(item int) {
	if len(s.items) == int(s.capacity) {
		return
	}
	s.items = append(s.items, item)
}

// Pop removes and returns the top item from the stack
// Time Complexity: O(1)
// Space Complexity: O(1)
func (s *Stack) Pop() int {
	if len(s.items) == 0 {
		return 0
	}
	item := s.items[len(s.items)-1]
	// Remove the top item
	s.items = s.items[:len(s.items)-1]
	return item
}

// Peek returns the top item from the stack without removing it
// Time Complexity: O(1)
// Space Complexity: O(1)
func (s *Stack) Peek() int {
	return s.items[len(s.items)-1]
}

// IsEmpty checks if the stack is empty		O(1)
func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

// Size returns the number of items in the stack	O(1)
func (s *Stack) Size() int {
	return len(s.items)
}

func (s *Stack) IsFull() bool {
	return len(s.items) == cap(s.items)
}
