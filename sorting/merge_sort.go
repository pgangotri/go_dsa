package sorting

import "fmt"

// merge combines two sorted slices into one sorted slice
func merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

// mergeSort sorts an array using the merge sort algorithm.
// It divides the array into halves, sorts each half, and merges them.
// Time Complexity: O(n log n) for all cases
// Space Complexity: O(n)
func mergeSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}
	mid := len(arr) / 2
	left := mergeSort(arr[:mid])
	right := mergeSort(arr[mid:])
	return merge(left, right)
}

// MergeSort is the exported wrapper for demonstration
func MergeSort() {
	a := []int{38, 27, 43, 3, 9, 82, 10}
	fmt.Print("Sorted array: ", mergeSort(a))
}
