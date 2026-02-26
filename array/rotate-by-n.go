package array

import "fmt"

func reverseArray(arr []int, start int, end int) []int {
	for start < end {
		endElem := arr[end]
		arr[end] = arr[start]
		arr[start] = endElem
		start++
		end--
	}
	return arr
}

func RotateArrayByKElemInRight() {
	arr := []int{1, 2, 3, 4, 5}
	k := 2
	arrSize := len(arr)
	reverseArray(arr, arrSize-k, arrSize-1)     // Reverse last k elems
	reverseArray(arr, 0, arrSize-k-1)           // Reverse first n - k elems
	findlArr := reverseArray(arr, 0, arrSize-1) // Reverse the arr
	fmt.Printf("\nArr [1, 2, 3, 4, 5] after rotating by %d is %v", k, findlArr)
}

func RotateArrayByKElemInLeft() {
	// 1. Reverse first k elements
	// 2. Reverse last n - k elements
	// 3. Reverse the array
}
