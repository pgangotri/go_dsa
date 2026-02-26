package sorting

import "fmt"

// bubbleSort sorts an array using the bubble sort algorithm.
// Time Complexity: O(n²) worst/avg, O(n) best (already sorted)
// Space Complexity: O(1)
func bubbleSort(a []int) []int {
	n := len(a)
	if n <= 1 {
		return a
	}

	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-i-1; j++ {
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
	return a
}

// BubbleSort is the exported wrapper for demonstration
func BubbleSort() {
	a := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Print("Sorted array: ", bubbleSort(a))
}
