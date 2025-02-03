package main

import (
	"reflect"
	"testing"
)

func TestTwoSumHashSolution(t *testing.T) {
	nums := []int{2, 7, 11, 15}
	result := TwoSumHashSolution(nums, 9)
	expected := []int{0, 1}

	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("TwoSumHashSolution(%v, %d) = %v, expected %v", nums, 9, result, expected)
	}
}

func TestTwoSumBruteForceSolution(t *testing.T) {
	nums := []int{3, 2, 4}
	result := TwoSumBruteForceSolution(nums, 6)
	expected := []int{1, 2}

	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("TwoSumBruteForceSolution(%v, %d) = %v, expected %v", nums, 6, result, expected)
	}
}

func TestTwoSumNoMatch(t *testing.T) {
	nums := []int{1, 2, 3}

	if TwoSumHashSolution(nums, 10) != nil {
		t.Fatalf("TwoSumHashSolution should return nil when no pair matches")
	}

	if TwoSumBruteForceSolution(nums, 10) != nil {
		t.Fatalf("TwoSumBruteForceSolution should return nil when no pair matches")
	}
}
