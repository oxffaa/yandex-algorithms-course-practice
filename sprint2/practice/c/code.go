package main

import "fmt"

/*
Comment it before submitting
*/
type ListNode struct {
	data string
	next *ListNode
}

func Solution(head *ListNode, idx int) *ListNode {
	if idx == 0 {
		return head.next
	}

	current := head
	prev_idx := idx - 1
	for i := 0; i < prev_idx; i++ {
		current = current.next
		if current == nil {
			return head
		}
	}

	if current.next == nil {
		return head
	}

	current.next = current.next.next
	return head
}

func main() {
	node3 := ListNode{"node3", nil}
	node2 := ListNode{"node2", &node3}
	node1 := ListNode{"node1", &node2}
	node0 := ListNode{"node0", &node1}
	newHead := Solution(&node0, 1)

	current := newHead
	for current != nil {
		fmt.Println(current.data)
		current = current.next
	}
	// result is : node0 -> node2 -> node3
}
