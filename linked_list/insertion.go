package linked_list

import "fmt"

func (ll *LinkedList) InsertNodeAtBegining(val int) {
	node := Node{
		Data: val,
		Next: ll.Head,
	}
	ll.Head = &node
	ll.Size++
}

func (ll *LinkedList) GetSize() {
	size := 0
	curr := ll.Head
	for curr != nil {
		size++
		curr = curr.Next
	}
	fmt.Println("List Size:", size)
}

func (ll *LinkedList) Search(ele int) bool {
	curr := ll.Head
	for curr != nil {
		if curr.Data == ele {
			return true
		}
		curr = curr.Next
	}
	return false
}

func (ll *LinkedList) InsertAfterGivenNode(data, newData int) {
	curr := ll.Head

	for curr != nil {
		if curr.Data == data {
			break
		}
		curr = curr.Next
	}

	node := &Node{
		Data: newData,
		Next: curr.Next,
	}
	curr.Next = node
}

func (ll *LinkedList) InsertBeforeGivenNode(data, newData int) {
	if ll.Head == nil {
		return
	}

	if ll.Head.Data == data {
		node := &Node{
			Data: newData,
			Next: ll.Head,
		}
		ll.Head = node
		return
	}

	prev := ll.Head

	for prev.Next != nil && prev.Next.Data != data {
		prev = prev.Next
	}
	if prev.Next == nil {
		return
	}
	node := &Node{
		Data: newData,
		Next: prev.Next,
	}
	prev.Next = node
}

func (ll *LinkedList) InsertAtGivenPosition(data, pos int) {
	if pos == 1 {
		node := &Node{
			Data: data,
			Next: ll.Head,
		}
		ll.Head = node
		return
	}
	currPos := 1
	curr := ll.Head

	for curr != nil {
		if currPos+1 == pos {
			break
		}
		curr = curr.Next
		currPos++
	}

	if curr == nil {
		return
	}

	node := &Node{
		Data: data,
		Next: curr.Next,
	}
	curr.Next = node
}

func (ll *LinkedList) InsertAtEnd(data int) {
	node := &Node{
		Data: data,
		Next: nil,
	}
	if ll.Head == nil {
		ll.Head = node
		return
	}
	curr := ll.Head
	for curr.Next != nil {
		curr = curr.Next
	}
	curr.Next = node
}

func main() {
	ll := NewLinkedList()
	ll.InsertNodeAtBegining(5)
	ll.InsertNodeAtBegining(6)
	ll.InsertNodeAtBegining(7)

	ll.InsertAfterGivenNode(6, 4)

	ll.InsertBeforeGivenNode(6, 9)
	ll.InsertBeforeGivenNode(9, 12)

	ll.InsertAtGivenPosition(24, 4)

	ll.InsertAtEnd(100)
	ll.InsertAtEnd(101)

	ll.Traverse()
	ll.GetSize()
	doExist := ll.Search(56)
	fmt.Println("Element exist:", doExist)
}
