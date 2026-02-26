package search

import "fmt"

// SingleElementInSortedArray finds the element that appears only once
// in a sorted array where every other element appears exactly twice.
// Time Complexity: O(log n)
// Space Complexity: O(1)
//
// Pattern: Before single element, pairs are at (even, odd) indices
//
//	After single element, pairs are at (odd, even) indices
//
// Example: [1,1,2,3,3,4,4,8,8] -> single element is 2
//
//	indices: 0,1 (pair) | 2 (single) | 3,4 (pair) | 5,6 (pair) | 7,8 (pair)
func SingleElementInSortedArray(arr []int) int {

	low := 0
	high := len(arr) - 1

	for low < high {
		mid := low + (high-low)/2

		// Ensure mid is even (start of a pair)
		if mid%2 == 1 {
			mid--
		}

		// If pair matches, single element is on the RIGHT
		if arr[mid] == arr[mid+1] {
			low = mid + 2
		} else {
			// Pair broken, single element is on the LEFT (or at mid)
			high = mid
		}
	}
	return arr[low]
}

func DemoSingleElement() {
	testCases := [][]int{
		{1, 1, 2, 3, 3, 4, 4, 8, 8},
		{3, 3, 7, 7, 10, 11, 11},
		{1, 1, 2, 2, 3},
		{1},
		{1, 2, 2},
	}

	for _, arr := range testCases {
		result := SingleElementInSortedArray(arr)
		fmt.Printf("Array: %v -> Single Element: %d\n", arr, result)
	}
}
