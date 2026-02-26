package search

import "fmt"

// linearSearch performs linear search on a slice.
// Returns the index if found, -1 otherwise.
// Time Complexity: O(n)
// Space Complexity: O(1)
func linearSearch(arr []int, target int) int {
	for i := 0; i < len(arr); i++ {
		if arr[i] == target {
			return i
		}
	}
	return -1
}

// LinearSearch is the exported wrapper for demonstration
func LinearSearch() {
	a := []int{2, 4, 6, 8, 10}
	fmt.Println("Linear Search Result Index:", linearSearch(a, 6))
}
