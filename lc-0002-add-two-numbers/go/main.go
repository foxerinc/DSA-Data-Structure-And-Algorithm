package main

import (
	"fmt"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	head := &ListNode{}

	current := head
	ln1, ln2 := l1, l2
	rest := 0

	for ln1 != nil || ln2 != nil {
		ln1Val := 0
		if ln1 != nil {
			ln1Val = ln1.Val
			ln1 = ln1.Next
		}

		ln2Val := 0
		if ln2 != nil {
			ln2Val = ln2.Val
			ln2 = ln2.Next
		}

		sum := ln1Val + ln2Val + rest
		rest = sum / 10
		current.Next = &ListNode{
			Val: sum % 10,
		}
		current = current.Next
	}

	if rest > 0 {
		current.Next = &ListNode{
			Val: rest,
		}
	}

	return head.Next
}

func main() {
	node5 := ListNode{
		Val:  9,
		Next: nil,
	}

	node4 := ListNode{
		Val:  9,
		Next: &node5,
	}

	node3 := ListNode{
		Val: 9,
	}

	node2 := ListNode{
		Val:  9,
		Next: &node3,
	}

	node1 := ListNode{
		Val:  9,
		Next: &node2,
	}

	fmt.Println(AddTwoNumbers(&node1, &node4))
}
