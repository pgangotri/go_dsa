package sorting

import "fmt"

// insertionSort sorts an array using the insertion sort algorithm.
// It builds the final sorted array one item at a time by finding
// the appropriate position within the sorted portion.
// Time Complexity: O(n²) worst/avg, O(n) best
// Space Complexity: O(1)
func insertionSort(a []int) []int {
	n := len(a)
	if n <= 1 {
		return a
	}
	// [12, 11, 13, 5, 6]
	for i := 1; i < n; i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j = j - 1
		}
		a[j+1] = key
	}
	return a
}

// InsertionSort is the exported wrapper for demonstration
func InsertionSort() {
	a := []int{12, 11, 13, 5, 6}
	fmt.Print("Sorted array: ", insertionSort(a))
}
