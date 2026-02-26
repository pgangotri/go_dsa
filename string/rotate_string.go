package string

import "strings"

// RotateString checks if s2 is a rotation of s1
// time complexity: O(n)
// space complexity: O(n)

func RotateString(s1 string, s2 string) bool {
	if len(s1) != len(s2) {
		return false
	}
	combined := s1 + s1
	return strings.Contains(combined, s2)
}
