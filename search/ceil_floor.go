package search

// Ceil and Floor in a sorted array
// Ceil is the smallest element in the array greater than or equal to the target
// Floor is the largest element in the array less than or equal to the target
// Time complexity: O(log n)
func ceil(arr []int, target int) int {
	low := 0
	high := len(arr) - 1
	res := -1

	for low <= high {
		mid := (low + high) / 2
		if arr[mid] >= target {
			res = arr[mid]
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return res
}

func floor(arr []int, target int) int {
	low := 0
	high := len(arr) - 1
	res := -1

	for low <= high {
		mid := (low + high) / 2
		if arr[mid] <= target {
			res = arr[mid]
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return res
}

func CeilAndFloor(arr []int, target int) (int, int) {
	ceil := ceil(arr, target)
	floor := floor(arr, target)
	return ceil, floor
}