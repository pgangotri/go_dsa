package string

import "fmt"

var romanMap = map[byte]int{
	'I': 1,
	'V': 5,
	'X': 10,
	'L': 50,
	'C': 100,
	'D': 500,
	'M': 1000,
}

// romanToInt converts a Roman numeral string to an integer.
// Time Complexity: O(n)
// Space Complexity: O(1)
func romanToInt(s string) int {
	total := 0
	n := len(s)

	for i := 0; i < n; i++ {
		value := romanMap[s[i]]

		if i+1 < n && romanMap[s[i+1]] > value {
			total -= value
		} else {
			total += value
		}
	}

	return total
}

// intToRoman converts an integer to a Roman numeral string.
// Time Complexity: O(1) - bounded by the size of the number
// Space Complexity: O(1)
func intToRoman(num int) string {
	vals := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	result := ""
	for i := 0; i < len(vals); i++ {
		for num >= vals[i] {
			num -= vals[i]
			result += syms[i]
		}
	}
	return result
}

// RomanToInt is the exported wrapper
func RomanToInt() {
	s := "MCMXCIV"
	fmt.Println("\nRoman to Integer conversion:", romanToInt(s))
}

// IntToRoman is the exported wrapper
func IntToRoman() {
	num := 1994
	fmt.Println("Integer to Roman conversion:", intToRoman(num))
}
