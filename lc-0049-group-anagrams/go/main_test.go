package main

import (
	"sort"
	"strings"
	"testing"
)

func canonicalGroups(groups [][]string) map[string]bool {
	result := make(map[string]bool)
	for _, group := range groups {
		cp := append([]string{}, group...)
		sort.Strings(cp)
		result[strings.Join(cp, ",")] = true
	}
	return result
}

func TestGroupAnagramsBasic(t *testing.T) {
	input := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	output := canonicalGroups(groupAnagrams(input))

	expected := []string{"ate,eat,tea", "ant,nat", "bat"}
	for _, key := range expected {
		if !output[key] {
			t.Fatalf("missing group %s in %v", key, output)
		}
	}
}

func TestGroupAnagramsSingleWord(t *testing.T) {
	input := []string{"abc"}
	output := groupAnagrams(input)
	if len(output) != 1 || len(output[0]) != 1 || output[0][0] != "abc" {
		t.Fatalf("expected single group [[abc]], got %v", output)
	}
}

func TestGroupAnagramsWithEmptyString(t *testing.T) {
	input := []string{"", ""}
	output := groupAnagrams(input)
	found := false
	for _, group := range output {
		if len(group) == 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected both empty strings to be grouped together, got %v", output)
	}
}
