package main

import (
	"fmt"
	"strings"
)

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	out := ""

	for _, val := range strs {
		out += val + "/"
	}
	return out
}

func (s *Solution) Decode(str string) []string {
	if strings.TrimSpace(str) == "" {
		return []string{}
	}
	out := strings.Split(str, "/")
	return out[:len(out)-1]
}

// import (
//     "fmt"
//     "strconv"
// )

// type Solution struct{}

// func (s *Solution) Encode(strs []string) string {
//     out := ""
//     for _, val := range strs {
//         out += fmt.Sprintf("%d#%s", len(val), val)
//     }
//     return out
// }

// func (s *Solution) Decode(str string) []string {
//     result := []string{}
//     i := 0

//     for i < len(str) {
//         // Cari '#'
//         j := i
//         for j < len(str) && str[j] != '#' {
//             j++
//         }

//         // Parse panjang
//         length, _ := strconv.Atoi(str[i:j])

//         // Extract string
//         result = append(result, str[j+1:j+1+length])

//         // Move pointer
//         i = j + 1 + length
//     }

//     return result
// }

// import (
//     "fmt"
//     "strconv"
// )

// type Solution struct{}

// func (s *Solution) Encode(strs []string) string {
//     encodedString := ""

//     for _, currentString := range strs {
//         lengthPrefix := len(currentString)
//         encodedString += fmt.Sprintf("%d#%s", lengthPrefix, currentString)
//     }

//     return encodedString
// }

// func (s *Solution) Decode(str string) []string {
//     decodedStrings := []string{}
//     currentPosition := 0

//     for currentPosition < len(str) {
//         // Cari posisi delimiter '#'
//         delimiterPosition := currentPosition
//         for delimiterPosition < len(str) && str[delimiterPosition] != '#' {
//             delimiterPosition++
//         }

//         // Parse angka panjang dari string
//         lengthString := str[currentPosition:delimiterPosition]
//         stringLength, _ := strconv.Atoi(lengthString)

//         // Ambil string sesuai panjang yang sudah di-parse
//         startPosition := delimiterPosition + 1
//         endPosition := startPosition + stringLength
//         extractedString := str[startPosition:endPosition]

//         decodedStrings = append(decodedStrings, extractedString)

//         // Pindah ke posisi string berikutnya
//         currentPosition = endPosition
//     }

//     return decodedStrings
// }

func main() {
	solution := Solution{}
	strs := []string{"hello world", "foo"}
	encode := solution.Encode(strs)
	decode := solution.Decode(encode)

	fmt.Println(encode, " ", decode, len(decode))
}
