package string

import "fmt"

// areAnagrams checks if two strings are anagrams of each other.
// Anagrams are words formed by rearranging the letters of another word.
// Time Complexity: O(n)
// Space Complexity: O(k) where k is the character set size
func areAnagrams(s1, s2 string) bool {
	if len(s1) != len(s2) {
		return false
	}

	counts := make(map[rune]int)

	for _, char := range s1 {
		counts[char]++
	}

	for _, char := range s2 {
		counts[char]--
		if counts[char] < 0 {
			return false
		}
	}

	return true
}

// AreAnagrams is the exported wrapper
func AreAnagrams() {
	s1 := "listen"
	s2 := "silent"
	fmt.Println("Are Anagrams:", areAnagrams(s1, s2))
}

