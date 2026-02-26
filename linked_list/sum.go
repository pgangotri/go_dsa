package linked_list

// 1. Write a function that takes two linked lists representing non-negative integers and returns a new linked list representing the sum of the two integers.
// 2. The digits are stored in reverse order, meaning the 1's digit is at the head of the list.
// 3. Example:
//    Input: (2 -> 4 -> 3) + (5 -> 6 -> 4)
//    Output: 7 -> 0 -> 8
//    Explanation: 342 + 465 = 807

func Sum(l1, l2 *LinkedList) *LinkedList {
	carry := 0
	sum := 0
	result := NewLinkedList()
	curr1 := l1.Head
	curr2 := l2.Head

	var tail *Node

	for curr1 != nil || curr2 != nil || carry != 0 {
		sum = carry
		if curr1 != nil {
			sum += curr1.Data
			curr1 = curr1.Next
		}
		if curr2 != nil {
			sum += curr2.Data
			curr2 = curr2.Next
		}
		carry = sum / 10

		newNode := &Node{Data: sum % 10}
		if result.Head == nil {
			result.Head = newNode
			tail = newNode
		} else {
			tail.Next = newNode
			tail = newNode
		}
		result.Size++
	}

	return result
}
