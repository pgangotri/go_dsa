package array

import "fmt"

func checkForSortedArr(arr []int) bool {
	arrLen := len(arr)

	for i := 1; i < arrLen; i++ {
		if arr[i] < arr[i-1] {
			return false
		}
	}
	return true
}

func IsSorted() {
	arr := []int{2, 3, 4, 5, 0}
	fmt.Println("\nIs arr sorted:", checkForSortedArr(arr))
}
