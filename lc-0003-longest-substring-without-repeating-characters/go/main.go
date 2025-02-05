package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	lastIndex := make(map[byte]int)
	maxLen := 0
	left := 0

	for right := 0; right < len(s); right++ {
		if idx, found := lastIndex[s[right]]; found && idx >= left {
			left = idx + 1
		}
		lastIndex[s[right]] = right
		curLen := right - left + 1
		if curLen > maxLen {
			maxLen = curLen
		}
	}

	return maxLen
}

func main() {

	fmt.Println(lengthOfLongestSubstring("dvdf"))
}
