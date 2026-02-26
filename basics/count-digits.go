package basics

import "fmt"

// Time complexity O(logN+1) ; N=number of digits
func countDegits(n int64) int {
	result := 0

	for n > 0 {
		n = n / 10
		result += 1
	}
	return result
}

func CountDegits() {
	fmt.Println("Digit Counts:", countDegits(10023007))
}
