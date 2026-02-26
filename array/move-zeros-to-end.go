package array

import "fmt"

// moveZerosToEnd moves all zeros to the end while maintaining order of non-zero elements.
// Time Complexity: O(n)
// Space Complexity: O(1)
func moveZerosToEnd(arr []int) []int {
	nonZeroIndex := 0

	for i := 0; i < len(arr); i++ {
		if arr[i] != 0 {
			// Swap non-zero element to the front by nonZeroIndex
			// This maintains the order of non-zero elements
			// and pushes zeros to the end
			arr[nonZeroIndex], arr[i] = arr[i], arr[nonZeroIndex]
			nonZeroIndex++
		}
	}
	return arr
}

// MoveZerosToEnd is the exported wrapper
func MoveZerosToEnd() {
	arr := []int{0, 9, 6, 0, 2, 1, 0, 4, 0, 0, 1, 0}
	fmt.Println("\nFinal Arr after moving 0 to end", moveZerosToEnd(arr))
}
