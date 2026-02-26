package linked_list

func merge(left, right *Node) *Node {
	newList := &Node{}
	curr := newList
	currL := left
	currR := right
	for currL != nil && currR != nil {
		if currL.Data <= currR.Data {
			curr.Next = currL
			currL = currL.Next
		} else {
			curr.Next = currR
			currR = currR.Next
		}
		curr = curr.Next
	}
	if currL != nil {
		curr.Next = currL
	} else if currR != nil {
		curr.Next = currR
	}
	return newList.Next
}

func Divide(head *Node) (*Node, *Node) {
	if head == nil || head.Next == nil {
		return head, nil
	}
	var mid *Node = nil
	slow := head
	fast := head.Next
	for fast != nil && fast.Next != nil {
		mid = slow
		slow = slow.Next
		fast = fast.Next.Next
	}
	if mid != nil {
		mid.Next = nil
		return head, slow
	}
	// List has exactly 2 nodes: split after head
	rightStart := head.Next
	head.Next = nil
	return head, rightStart
}

func MergeSort(head *Node) *Node {
	if head == nil || head.Next == nil {
		return head
	}
	left, right := Divide(head)
	left = MergeSort(left)
	right = MergeSort(right)
	return merge(left, right)
}
