package main

import (
	"reflect"
	"testing"
)

func listFromDigits(digits []int) *ListNode {
	dummy := &ListNode{}
	current := dummy
	for _, digit := range digits {
		current.Next = &ListNode{Val: digit}
		current = current.Next
	}
	return dummy.Next
}

func digitsFromList(head *ListNode) []int {
	var digits []int
	for head != nil {
		digits = append(digits, head.Val)
		head = head.Next
	}
	return digits
}

func TestAddTwoNumbersBasic(t *testing.T) {
	l1 := listFromDigits([]int{2, 4, 3})
	l2 := listFromDigits([]int{5, 6, 4})
	got := digitsFromList(AddTwoNumbers(l1, l2))
	want := []int{7, 0, 8}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AddTwoNumbers basic case = %v, want %v", got, want)
	}
}

func TestAddTwoNumbersCarryChain(t *testing.T) {
	l1 := listFromDigits([]int{9, 9, 9, 9, 9, 9, 9})
	l2 := listFromDigits([]int{9, 9, 9, 9})
	got := digitsFromList(AddTwoNumbers(l1, l2))
	want := []int{8, 9, 9, 9, 0, 0, 0, 1}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AddTwoNumbers carry chain = %v, want %v", got, want)
	}
}

func TestAddTwoNumbersSingleZero(t *testing.T) {
	l1 := listFromDigits([]int{0})
	l2 := listFromDigits([]int{0})
	got := digitsFromList(AddTwoNumbers(l1, l2))
	want := []int{0}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AddTwoNumbers single zero = %v, want %v", got, want)
	}
}
