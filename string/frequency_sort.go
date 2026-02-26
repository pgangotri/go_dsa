package string

import (
	"fmt"
	"sort"
)

// FrequencySort sorts characters in a string by their frequency.
// If two characters have the same frequency, they are sorted by their lexicographical order.
// For example, the string "hellothere" would be sorted to ['e', 'h', 'l', 'o', 'r', 't']
// Time Complexity: O(n log n) due to sorting
// Space Complexity: O(n) for the frequency map and the result slice

func FrequencySort() {
	s := "hellothere"
	freq := map[rune]int{}
	for _, c := range s {
		freq[c]++
	}

	type charFreq struct {
		char  rune
		count int
	}
	var charFreqs []charFreq
	for char, count := range freq {
		charFreqs = append(charFreqs, charFreq{char, count})
	}
	sort.Slice(charFreqs, func(i, j int) bool {
		if charFreqs[i].count != charFreqs[j].count {
			return charFreqs[i].count > charFreqs[j].count
		}
		return charFreqs[i].char < charFreqs[j].char
	})
	fmt.Println(charFreqs)
	var result []string
	for _, charFreq := range charFreqs {
		result = append(result, string(charFreq.char))
	}
	fmt.Println("Char per freq sort:\n", result)
}
