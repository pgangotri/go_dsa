package linked_list

func Reverse(ll *Node) *Node {
	var prev *Node
	curr := ll
	for curr != nil {
		temp := curr.Next
		curr.Next = prev
		prev = curr
		curr = temp
	}
	return prev
}
