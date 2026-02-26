package search

import "fmt"

func searchRotatedSortedArray(arr []int, target int) int {
	low := 0
	high := len(arr) - 1

	for low <= high {
		mid := low + (high-low)/2
		if arr[mid] == target {
			return mid
		}
		// Check if left half is sorted
		if arr[low] <= arr[mid] {
			// Check if target is in left half
			if arr[low] <= target && target < arr[mid] {
				high = mid - 1
			}
		}
		// Check if right half is sorted
		if arr[mid] < target && target <= arr[high] {
			low = mid + 1
		}
	}
	return -1
}

// Search in sorted rotated array with duplicates
func searchRotatedSortedArrayWithDuplicates(arr []int, target int) int {
	low := 0
	high := len(arr) - 1

	for low <= high {
		mid := low + (high-low)/2
		if arr[mid] == target {
			return mid
		}
		// If mid, low and high are the same, we need to move the pointers
		// since mid is not the target so low and high are not the target either
		// we need to move the pointers to the next element
		if arr[mid] == arr[low] && arr[mid] == arr[high] {
			low++
			high--
		}
		// It means left part is sorted
		if arr[low] <= arr[mid] {
			// Check if target is in left half
			if arr[low] <= target && target < arr[mid] {
				high = mid - 1
			} else {
				low = mid + 1
			}
		} else {
			// Check if target is in right half
			if arr[mid] < target && target <= arr[high] {
				low = mid + 1
			} else {
				high = mid - 1
			}
		}
	}
	return -1
}

// Time Complexity: O(log n)
// Space Complexity: O(1)
func SearchRotatedSortedArray() {
	arr := []int{4, 5, 6, 7, 0, 1, 2}
	target := 0
	fmt.Println("Index of target in rotated sorted array:", searchRotatedSortedArray(arr, target))
}

func SearchRotatedSortedArrayWithDuplicates() {
	arr := []int{4, 5, 6, 6, 7, 0, 1, 2}
	target := 0
	fmt.Println("Index of target in rotated sorted array with duplicates:", searchRotatedSortedArrayWithDuplicates(arr, target))
}
