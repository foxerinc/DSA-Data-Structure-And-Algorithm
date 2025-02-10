package main

import "testing"

func TestIsAnagramTrueCases(t *testing.T) {
	if !isAnagram("anagram", "nagaram") {
		t.Fatalf("expected anagram -> nagaram to be true")
	}

	if !isAnagram("", "") {
		t.Fatalf("empty strings should be anagrams")
	}
}

func TestIsAnagramFalseCases(t *testing.T) {
	if isAnagram("rat", "car") {
		t.Fatalf("rat and car are not anagrams")
	}

	if isAnagram("a", "aa") {
		t.Fatalf("different lengths should not be anagrams")
	}
}
