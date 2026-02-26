package string

import "fmt"

// IsIsomorphic checks if two strings are isomorphic
// Two strings s and t are isomorphic if the characters in s can be replaced to get t.
// All occurrences of a character must be replaced with another character while preserving the order of characters.
// No two characters may map to the same character, but a character may map to itself.

func IsIsomorphic() {
	s1 := "paper"
	s2 := "titly"
	isIsomorphic := true
	arr1 := make([]int, 256)
	arr2 := make([]int, 256)
	for i := 0; i < len(s1); i++ {
		if arr1[s1[i]] != arr2[s2[i]] {
			isIsomorphic = false
			break
		}
		arr1[s1[i]] = i + 1
		arr2[s2[i]] = i + 1
	}
	fmt.Println("Largest odd string:", isIsomorphic)
}
