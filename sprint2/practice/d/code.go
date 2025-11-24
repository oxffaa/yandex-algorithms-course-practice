package main

import "fmt"

/*
Comment it before submitting
*/
type ListNode struct {
	data string
	next *ListNode
}

func Solution(head *ListNode, elem string) int {
	res := -1

	for i, current := 0, head; current != nil; i++ {
		if current.data == elem {
			res = i
			break
		}

		current = current.next
	}

	return res
}

func test() {
	node3 := ListNode{"node3", nil}
	node2 := ListNode{"node2", &node3}
	node1 := ListNode{"node1", &node2}
	node0 := ListNode{"node0", &node1}
	idx := Solution(&node0, "node2")
	fmt.Println(idx)
	// result is : idx == 2
}
