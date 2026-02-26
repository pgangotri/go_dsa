package search

import "fmt"

// binarySearch performs binary search on a sorted slice.
// Returns the index if found, -1 otherwise.
// Time Complexity: O(log n)
// Space Complexity: O(1)
func binarySearch(arr []int, target int) int {
	low, high := 0, len(arr)-1

	for low <= high {
		mid := low + (high-low)/2 // Prevents overflow
		if arr[mid] == target {
			return mid
		} else if arr[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

// BinarySearch is the exported wrapper for demonstration
func BinarySearch() {
	a := []int{2, 4, 6, 8, 10}
	fmt.Println("Binary Search Result Index:", binarySearch(a, 6))
}
