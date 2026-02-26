package linked_list

// HasLoop checks if there is a loop in the linked list using Floyd's Tortoise and Hare algorithm.
// It uses two pointers, slow and fast, to traverse the list. The slow pointer moves one step at a time,
// while the fast pointer moves two steps at a time. If there is a loop, the fast pointer will eventually
// meet the slow pointer. If there is no loop, the fast pointer will reach the end of the list.
// The time complexity of this algorithm is O(n) and the space complexity is O(1).
func HasLoop(head *Node) bool {
	if head == nil {
		return false
	}
	slow := head
	fast := head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}

// Starting point of loop
// If a loop is detected, we reset one pointer to the head of the list and keep the other pointer at the meeting point.
// Then we move both pointers one step at a time until they meet again. The point at which they meet will be the starting point of the loop.
// Idea behind this is that the distance from the head to the start of the loop is equal to the distance from the meeting point to the start of the loop.
// How: Let's say the distance from the head to the start of the loop is 'a',
// the distance from the start of the loop to the meeting point is 'b',
// and the length of the loop is 'c'. When the fast pointer meets the slow pointer, it has traveled 'a + b + n*c' (where n is an integer) steps,
// while the slow pointer has traveled 'a + b' steps. Since the fast pointer moves twice as fast as the slow pointer, we can set up the equation: 2*(a + b) = a + b + n*c.
// Simplifying this gives us: a + b = n*c,
// which means that when we reset one pointer to the head and move both pointers one step at a time, they will meet at the starting point of the loop after 'a' steps.

func FindLoopStart(head *Node) *Node {
	if head == nil {
		return nil
	}
	slow := head
	fast := head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			break
		}
	}
	if fast == nil || fast.Next == nil {
		return nil // No loop
	}
	slow = head
	for slow != fast {
		slow = slow.Next
		fast = fast.Next
	}
	return slow // Starting point of loop
}

func FindLoopLength(head *Node) int {
	if head == nil {
		return 0
	}
	slow := head
	fast := head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			length := 1
			slow = slow.Next
			for slow != fast {
				slow = slow.Next
				length++
			}
			return length // Length of loop
		}
	}
	return 0 // No loop
}

// What if loop is only head and there is only one node in the list? In this case, 
// the fast pointer will meet the slow pointer immediately, and the loop will be detected.
// The starting point of the loop will be the head itself, and the length of the loop will be 1.
// This is because the single node points to itself, creating a loop of length 1.

