package array

import "fmt"

// [1,2,2,2,3,3,4,5]
func removeDuplicates(arr []int) int {
	i := 0
	for j := 1; j < len(arr); j++ {
		if arr[j] != arr[i] {
			i++
			arr[i] = arr[j]
		}
	}
	return i + 1
}

func RemoveDuplicates() {
	arr := []int{1, 2, 2, 2, 3, 3, 4, 5}

	k := removeDuplicates(arr)

	fmt.Println("\nArray after removing dupliactes::")
	for i := 0; i < k; i++ {
		fmt.Print(arr[i])
	}
}
