package main

import (
	"fmt"
)

func topKFrequent(nums []int, k int) []int {
	freqMap := make(map[int]int)
	for _, num := range nums {
		freqMap[num]++
	}

	buckets := make([][]int, len(nums))
	for num, freq := range freqMap {
		buckets[freq] = append(buckets[freq], num)
	}

	result := []int{}
	for i := len(buckets) - 1; i >= 0 && len(result) < k; i-- {
		result = append(result, buckets[i]...)
	}

	return result[:k]
}

// func topKFrequent(nums []int, k int) []int {
//     freqMap := make(map[int]int)
//     for _, num := range nums {
//         freqMap[num]++
//     }

//     uniqueNums := make([]int, 0, len(freqMap))
//     for num := range freqMap {
//         uniqueNums = append(uniqueNums, num)
//     }

//     slices.SortFunc(uniqueNums, func(a, b int) int {
//         return freqMap[b] - freqMap[a]
//     })

//     return uniqueNums[:k]
// }

func main() {
	listOfNum := []int{4, 4}
	fmt.Println(topKFrequent(listOfNum, 2))
}
