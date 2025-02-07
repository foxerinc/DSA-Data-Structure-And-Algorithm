package main

import "fmt"

func groupAnagrams(strs []string) [][]string {
	siganaturesMap := make(map[[26]int][]string)

	for _, word := range strs {
		signature := [26]int{}
		for _, char := range word {
			signature[char-'a']++
		}
		siganaturesMap[signature] = append(siganaturesMap[signature], word)
	}

	out := [][]string{}

	for _, value := range siganaturesMap {
		out = append(out, value)
	}

	return out

}

func main() {
	s := []string{"act", "pots", "tops", "cat", "stop", "hat"}
	fmt.Println(groupAnagrams(s))
}

//1 LOOP OPVER THE STRING ARRAY
//2 FOR EACH VAL -> LOOP OVER THE NEXT INDEX OF ARRAY
//3. IN SECOND LOOP CHECK IF IT ANAGARAM OR NOT
//4. IF YES ADD TO A ADD TO A LIST
