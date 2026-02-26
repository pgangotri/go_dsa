package linked_list

// Intuition: The head node is deleted by simply moving the head pointer to the next node.
// Time complexity: O(1)
// Space complexity: O(1)
func (ll *LinkedList) DeleteFromStart() {
	if ll.Head == nil {
		return
	}
	curr := ll.Head
	ll.Head = curr.Next
}

//
func (ll *LinkedList) DeleteNodeAtKPos(k int) {
	if ll.Head == nil || k < 1 {
		return
	}
	if k == 1 {
		ll.Head = ll.Head.Next
		return
	}
	curr := ll.Head
	// Traverse to the (k-1)th node
	// We stop at (k-1)th node to change its Next pointer
	// to skip the kth node
	for i := 1; i < k-1 && curr != nil; i++ {
		curr = curr.Next
	}

	if curr == nil || curr.Next == nil {
		return
	}

	curr.Next = curr.Next.Next
	return
}

func (ll *LinkedList) DeleteNodeAtLastPos() {
	if ll.Head == nil {
		return
	}
	if ll.Head.Next == nil {
		ll.Head = nil
		return
	}
	curr := ll.Head
	// Traverse to the second last node
	// We stop at second last node to change its Next pointer to nil
	for curr.Next.Next != nil {
		curr = curr.Next
	}
	curr.Next = nil
	return
}

// By default, Go's garbage collector will handle memory deallocation.
// To delete the entire linked list, we can simply set the head to nil.
// However, we can explicitly break the links between nodes to help
// the garbage collector reclaim memory more efficiently.
func (ll *LinkedList) DeleteLinkedList() {
	curr := ll.Head
	for curr != nil {
		temp := curr.Next
		curr.Next = nil
		curr = temp
	}
	ll.Head = nil
}

func (ll *LinkedList) DeleteNthNodeFromEnd(n int) {
	if ll.Head == nil || n < 1 {
		return
	}
	dummy := &Node{Next: ll.Head}
	slow, fast := dummy, dummy

	// Move fast pointer n steps ahead
	for i := 0; i < n; i++ {
		if fast.Next == nil {
			return // n is greater than the length of the list
		}
		fast = fast.Next
	}

	// Move both pointers until fast reaches the end
	for fast.Next != nil {
		slow = slow.Next
		fast = fast.Next
	}

	// Delete the nth node from the end
	slow.Next = slow.Next.Next
	ll.Head = dummy.Next
}

func (ll *LinkedList) DeleteMidNode() {
	if ll.Head == nil || ll.Head.Next == nil {
		ll.Head = nil
		return
	}
	slow, fast := ll.Head, ll.Head
	var prev *Node
	for fast != nil && fast.Next != nil {
		prev = slow
		slow = slow.Next
		fast = fast.Next.Next
	}
	prev.Next = slow.Next
}

func (ll *LinkedList) DeleteAllNodesWithGivenValue(value int) {
	dummy := &Node{Next: ll.Head}
	curr := dummy
	for curr.Next != nil {
		if curr.Next.Data == value {
			curr.Next = curr.Next.Next
		} else {
			curr = curr.Next
		}
	}
	ll.Head = dummy.Next
}

