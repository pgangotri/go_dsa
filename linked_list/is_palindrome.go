package linked_list

// Brute Force Approach: O(n) time and O(n) space
// 1. Traverse the linked list and store the elements in an array.
// 2. Traverse the list again and compare each element with the corresponding element from the array.

// 1=>2=>3=>4=>3=>2=>1

// Optimal Approach: O(n) time and O(1) space
// 1. Find the middle of the linked list using the slow and fast pointer technique.
// 2. Reverse the second half of the linked list.
// 3. Compare the first half and the reversed second half of the linked list.
func IsPalindrome(head *Node) bool {
	if head == nil || head.Next == nil {
		return true
	}

	// Step 1: Find the middle of the linked list
	slow := head
	fast := head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	// Step 2: Reverse the second half of the linked list
	var prev *Node
	curr := slow
	for curr != nil {
		temp := curr.Next
		curr.Next = prev
		prev = curr
		curr = temp
	}

	// Step 3: Compare the first half and the reversed second half
	firstHalf := head
	secondHalf := prev
	for secondHalf != nil {
		if firstHalf.Data != secondHalf.Data {
			return false
		}
		firstHalf = firstHalf.Next
		secondHalf = secondHalf.Next
	}

	return true
}
