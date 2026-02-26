package search

import "fmt"

// Peak Element is the element that is greater than its neighbors
// First element can be a peak element if it is greater than the second element
// Last element can be a peak element if it is greater than the second last element
// Time Complexity: O(log n)
// Space Complexity: O(1)
// Pattern: Binary Search
// Example: [1,2,3,4,5] -> 5 is a peak element
func peakElement(arr []int) int {
	low := 0
	high := len(arr) - 1

	for low < high {
		mid := low + (high-low)/2

		// Idea is to move towards the greater element
		// If the current element is greater than the next element, then the peak element is in the left half including the current element
		// Otherwise, the peak element is in the right half excluding the current element
		if arr[mid] > arr[mid+1] {
			high = mid
		} else {
			low = mid + 1
		}
	}
	// At the end of the loop, low and high will be pointing to the peak element
	return arr[low]
}

func DemoPeakElement() {
	arr := []int{1, 2, 3, 4, 5}
	fmt.Println("Peak element in the array:", peakElement(arr))
}
