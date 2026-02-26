package linked_list

// Intuition: List1 = [unique part a] → [common part c]; List2 = [unique part b] → [same c].
// Switching paths cancels out the length difference: each pointer goes (a + c) then (b) or (b + c) then (a).
// So both travel exactly (a + b + c) and meet at the start of c, or both hit nil if no intersection.
// Time complexity: O(m + n)
// Space complexity: O(1)

func FindIntersection(head1 *Node, head2 *Node) *Node {
	if head1 == nil || head2 == nil {
		return nil
	}
	curr1 := head1
	curr2 := head2
	for curr1 != curr2 {
		if curr1 == nil {
			curr1 = head2
		} else {
			curr1 = curr1.Next
		}
		if curr2 == nil {
			curr2 = head1
		} else {
			curr2 = curr2.Next
		}
	}
	return curr1
}
