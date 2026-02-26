package sorting

import "fmt"

// selectionSort sorts an array using the selection sort algorithm.
// It repeatedly selects the smallest element from the unsorted portion
// and moves it to the sorted portion.
// Time Complexity: O(n²) for all cases
// Space Complexity: O(1)
func selectionSort(a []int) []int {
	n := len(a)
	if n <= 1 {
		return a
	}

	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if a[j] < a[minIdx] {
				minIdx = j
			}
		}
		a[i], a[minIdx] = a[minIdx], a[i]
	}
	return a
}

// SelectionSort is the exported wrapper for demonstration
func SelectionSort() {
	a := []int{64, 25, 12, 22, 11}
	fmt.Print("Sorted array: ", selectionSort(a))
}
