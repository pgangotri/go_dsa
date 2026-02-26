package linked_list

import "fmt"

// Node represents a single node in the linked list
type Node struct {
	Data int
	Next *Node
}

// LinkedList represents the linked list structure
type LinkedList struct {
	Head *Node
	Size int
}

// NewLinkedList creates a new empty linked list
func NewLinkedList() *LinkedList {
	return &LinkedList{
		Head: nil,
		Size: 0,
	}
}

func (ll *LinkedList) Traverse() {
	curr := ll.Head
	fmt.Print("List:")
	for curr != nil {
		fmt.Print(curr.Data)
		curr = curr.Next
		if curr != nil {
			fmt.Print("-->")
		}
	}
}
