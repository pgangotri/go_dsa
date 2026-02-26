package basics

import "fmt"

// Time complexity O(logN+1) ; N=number of digits
func reverse(n int64) int64 {
	result := int64(0)

	for n > 0 {
		c := n % 10
		n = n / 10
		result = (result * 10) + c
	}
	return result
}

func ReverseNumber() {
	fmt.Println("Reversed Number:", reverse(10023007))
}
