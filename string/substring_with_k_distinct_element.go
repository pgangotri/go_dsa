package string

import "fmt"

// SubstringWithKDistinctElements finds all substrings of the given string 's'
// that contain exactly 'k' distinct characters.
// Time Complexity: O(n^2) where n is the length of the string.
// func SubstringWithKDistinctElements(s string, k int) []string {
// 	result := []string{}
// 	n := len(s)

// 	for i := 0; i < n; i++ {
// 		charCount := make(map[rune]int)
// 		for j := i; j < n; j++ {
// 			charCount[rune(s[j])]++
// 			if len(charCount) > k {
// 				break
// 			}
// 			if len(charCount) == k {
// 				result = append(result, s[i:j+1])
// 			}
// 		}
// 	}

// 	return result
// }

func atMostKDistinct(s string, k int) int {
	count := make(map[rune]int)
	left, right := 0, 0
	result := 0

	for right < len(s) {
		count[rune(s[right])]++
		right++

		for len(count) > k {
			count[rune(s[left])]--
			if count[rune(s[left])] == 0 {
				delete(count, rune(s[left]))
			}
			left++
		}

		result += right - left
	}
	return result
}


// Time Complexity: O(n) where n is the length of the string.
func SubstringWithKDistinctElements() {
	s := "sjxgbjhxbsjx"
	k := 3
	result := atMostKDistinct(s, k) - atMostKDistinct(s, k-1)
	fmt.Printf("Number of substrings with exactly %d distinct characters in \"%s\": %d\n", k, s, result)
}
