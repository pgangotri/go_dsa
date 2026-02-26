package array

import "fmt"

// Given a non-empty array of integers arr, every element appears twice except for one. Find that single one.

func FindUniqueElem() {
	arr := []int{1, 3, 2, 2, 3, 5, 1, 4, 4}

	var uniqueElem int

	for i := 0; i < len(arr); i++ {
		uniqueElem = uniqueElem ^ arr[i]
	}

	fmt.Println("\nSingle element in arr:", uniqueElem)
}
