package array

// RearrangeArray012 rearranges an array consisting of 0s, 1s, and 2s in a single pass.
// Time Complexity: O(n)
// Space Complexity: O(1)
// Uses the Dutch National Flag algorithm.
func RearrangeArray012(arr []int) []int {
	low, mid, high := 0, 0, len(arr)-1
	for mid <= high {
		switch arr[mid] {
		case 0:
			arr[low], arr[mid] = arr[mid], arr[low]
			low++
			mid++
		case 1:
			mid++
		case 2:
			arr[mid], arr[high] = arr[high], arr[mid]
			high--
		}
	}
	return arr
}

func RearrangeArray012Wrapper() {
	arr := []int{0, 1, 2, 0, 1, 2, 1, 0, 2, 1, 0}
	RearrangeArray012(arr)
}
