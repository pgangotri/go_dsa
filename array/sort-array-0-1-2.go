package array

import "fmt"

// Sort array of 0,1,2 in ascending order
func SortArray() {
	arr := []int{0, 1, 0, 1, 1, 0, 2, 1, 2}

	low := 0
	mid := 0
	high := len(arr) - 1

	for mid <= high {
		if arr[mid] == 0 {
			temp := arr[mid]
			arr[mid] = arr[low]
			arr[low] = temp
			low++
			mid++
		} else if arr[mid] == 1 {
			mid++
		} else {
			temp := arr[high]
			arr[high] = arr[mid]
			arr[mid] = temp
			high--
		}
	}
	fmt.Println("Sorted array of 0,1,2 :", arr)
}
