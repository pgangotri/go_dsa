package search

import "fmt"

// Square Root of a number using binary search
// Time Complexity: O(log n)
// Space Complexity: O(1)
// Pattern: Binary Search
// if perfect square does not exist, then return the floor of the square root
func SquareRoot(n int) int {
	low := 0
	high := n
	ans := -1

	for low <= high {
		mid := low + (high-low)/2

		if mid*mid <= n {
			ans = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return ans
}

func DemoSquareRoot() {
	fmt.Println("Square root of 16 is:", SquareRoot(16))
}
