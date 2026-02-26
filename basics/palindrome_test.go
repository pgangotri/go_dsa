package basics

import "testing"

func Test_checkIfNumIsPalindrome(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want string
	}{
		{name: "palindrome - 121", n: 121, want: "Palindrome Number"},
		{name: "palindrome - 1221", n: 1221, want: "Palindrome Number"},
		{name: "palindrome - 11", n: 11, want: "Palindrome Number"},
		{name: "palindrome - 1", n: 1, want: "Palindrome Number"},
		{name: "palindrome - 0", n: 0, want: "Palindrome Number"},
		{name: "palindrome - 12321", n: 12321, want: "Palindrome Number"},
		{name: "palindrome - 1234321", n: 1234321, want: "Palindrome Number"},
		{name: "not palindrome - 123", n: 123, want: "Not Palindrome"},
		{name: "not palindrome - 100", n: 100, want: "Not Palindrome"},
		{name: "not palindrome - 10", n: 10, want: "Not Palindrome"},
		{name: "negative number", n: -121, want: "Not Palindrome"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkIfNumIsPalindrome(tt.n); got != tt.want {
				t.Errorf("checkIfNumIsPalindrome(%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}
