package basics

import "fmt"

// checkIfNumIsPalindrome checks if a number is a palindrome.
// A palindrome number reads the same backward as forward.
// Time Complexity: O(log n) where n is the number
// Space Complexity: O(1)
func checkIfNumIsPalindrome(n int) string {
	if n < 0 {
		return "Not Palindrome"
	}
	reverse := 0
	input := n
	for n > 0 {
		c := n % 10
		n = n / 10
		reverse = reverse*10 + c
	}
	if reverse == input {
		return "Palindrome Number"
	}
	return "Not Palindrome"
}

// CheckIfNumIsPalindrome is the exported wrapper
func CheckIfNumIsPalindrome() {
	fmt.Println("Number is:", checkIfNumIsPalindrome(121))
}
