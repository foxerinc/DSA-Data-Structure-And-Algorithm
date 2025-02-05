package main

import "testing"

func TestLengthOfLongestSubstringBasic(t *testing.T) {
	got := lengthOfLongestSubstring("abcabcbb")
	if got != 3 {
		t.Fatalf("lengthOfLongestSubstring(\"abcabcbb\") = %d, want 3", got)
	}
}

func TestLengthOfLongestSubstringWithRepeats(t *testing.T) {
	got := lengthOfLongestSubstring("bbbbb")
	if got != 1 {
		t.Fatalf("lengthOfLongestSubstring(\"bbbbb\") = %d, want 1", got)
	}
}

func TestLengthOfLongestSubstringMixed(t *testing.T) {
	got := lengthOfLongestSubstring("pwwkew")
	if got != 3 {
		t.Fatalf("lengthOfLongestSubstring(\"pwwkew\") = %d, want 3", got)
	}
}

func TestLengthOfLongestSubstringEmpty(t *testing.T) {
	if lengthOfLongestSubstring("") != 0 {
		t.Fatalf("lengthOfLongestSubstring empty string should be 0")
	}
}
