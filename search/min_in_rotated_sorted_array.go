package search

import "fmt"

func searchMinInRotatedArr(arr []int, low, high int) int {
	min := arr[0]
	for low <= high {
		mid := low + (high-low)/2
		fmt.Println(low, high, mid, min, arr[mid])
		if arr[mid] < min {
			min = arr[mid]
		}
		if arr[high] < arr[mid] {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return min
}

func SearchMinInRotatedArr() {
	arr := []int{4, 5, 6, 7, 0, 1, 2}
	low := 0
	high := len(arr) - 1
	fmt.Println("Minimum element in rotated sorted array:", searchMinInRotatedArr(arr, low, high))
}
