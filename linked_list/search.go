package linked_list

func (ll *LinkedList) GetNthNode(n int) int {
	if ll.Head == nil || n < 1 {
		return -1 // Indicating that the node doesn't exist
	}
	curr := ll.Head
	for i := 1; i < n && curr != nil; i++ {
		curr = curr.Next
	}
	if curr == nil {
		return -1 // Indicating that the node doesn't exist
	}
	return curr.Data
}


// Intiution: Use two pointers: mainPtr and refPtr.
// 
func (ll *LinkedList) GetNthNodeFromEnd(key int) int {
	if ll.Head == nil || key < 1 {
		return -1 // Indicating that the node doesn't exist
	}

	mainPtr := ll.Head
	refPtr := ll.Head

	count := 0
	for count < key {
		if refPtr == nil {
			return -1 // Indicating that the node doesn't exist
		}
		refPtr = refPtr.Next
		count++
	}

	for refPtr != nil {
		mainPtr = mainPtr.Next
		refPtr = refPtr.Next
	}

	return mainPtr.Data
}
