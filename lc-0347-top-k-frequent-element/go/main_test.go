package main

import (
	"reflect"
	"sort"
	"testing"
)

func sortedInts(nums []int) []int {
	out := append([]int(nil), nums...)
	sort.Ints(out)
	return out
}

func TestTopKFrequentBasic(t *testing.T) {
	nums := []int{1, 1, 1, 2, 2, 3}
	got := topKFrequent(nums, 2)
	want := []int{1, 2}
	if !reflect.DeepEqual(sortedInts(got), sortedInts(want)) {
		t.Fatalf("topKFrequent basic = %v, want %v", got, want)
	}
}

func TestTopKFrequentSingleElement(t *testing.T) {
	nums := []int{4}
	got := topKFrequent(nums, 1)
	if len(got) != 1 || got[0] != 4 {
		t.Fatalf("expected [4], got %v", got)
	}
}

func TestTopKFrequentAllSame(t *testing.T) {
	nums := []int{4, 4, 4}
	got := topKFrequent(nums, 1)
	if len(got) != 1 || got[0] != 4 {
		t.Fatalf("expected [4], got %v", got)
	}
}
