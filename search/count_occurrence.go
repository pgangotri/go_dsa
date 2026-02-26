package search

// firstOccurrence finds the first occurrence of a target in a sorted array
// Time Complexity: O(log n)
// Space Complexity: O(1)
func firstOccurrence(arr []int, target int) int {
	low := 0
	high := len(arr) - 1
	res := -1

	for low <= high {
		mid := low + (high-low)/2
		if arr[mid] == target {
			res = mid
			high = mid - 1
		} else if arr[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return res
}

// lastOccurrence finds the last occurrence of a target in a sorted array
// Time Complexity: O(log n)
// Space Complexity: O(1)
func lastOccurrence(arr []int, target int) int {
	low := 0
	high := len(arr) - 1
	res := -1

	for low <= high {
		mid := low + (high-low)/2
		if arr[mid] == target {
			res = mid
			low = mid + 1
		} else if arr[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return res
}

// CountOccurrence counts the number of occurrences of a target in a sorted array
// Time Complexity: O(2*log n) = O(log n)
// Space Complexity: O(1)
func CountOccurrence(arr []int, target int) int {
	first := firstOccurrence(arr, target)
	last := lastOccurrence(arr, target)
	return last - first + 1
}
