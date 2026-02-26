package array

// RearrangePositiveNegative rearranges the array such that positive and negative numbers
// are placed at alternate positions. If there are extra positive or negative numbers,
// they are placed at the end of the array.
// Time Complexity: O(n)
// Space Complexity: O(1)
func RearrangePositiveNegative(arr []int) []int {
	n := len(arr)
	positiveIndex, negativeIndex := 0, 1

	for positiveIndex < n && negativeIndex < n {
		// Find the next positive number at even index
		for positiveIndex < n && arr[positiveIndex] >= 0 {
			positiveIndex += 2
		}
		// Find the next negative number at odd index
		for negativeIndex < n && arr[negativeIndex] < 0 {
			negativeIndex += 2
		}
		// Swap if both indices are within bounds
		if positiveIndex < n && negativeIndex < n {
			arr[positiveIndex], arr[negativeIndex] = arr[negativeIndex], arr[positiveIndex]
		}
	}

	return arr
}
	