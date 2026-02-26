package array

import "fmt"

// Given an integer N and an array of size N-1 containing N-1 numbers between 1 to N.
// Find the number(between 1 to N), that is not present in the given array.
func FindMissingNumber() {
	arr := []int{1, 3, 7, 4, 5}

	for i := 0; i < len(arr); i++ {
		val := arr[i]
		if val < 0 {
			val = val * -1
		}
		if len(arr)-1 < (val - 1) {
			continue
		}
		arr[val-1] = -arr[val-1]
	}
	result := -1
	for i := 0; i < len(arr); i++ {
		if arr[i] > 0 {
			result = i + 1
			break
		}
	}
	fmt.Println("\nMissing number is:", result)
}


// Approach2 : Using XOR

func FindMissingNumberXOR() {
	arr := []int{1, 3, 7, 4, 5}
	n := len(arr) + 1 // Since one number is missing

	xorFull := 0
	xorArr := 0
	for i := 0; i < n - 1; i++ {
		xorArr = xorArr ^ arr[i]
		xorFull = xorFull ^ (i + 1)
	}

	xorFull = xorFull ^ n // Include the last number 'n' in the full XOR

	missingNumber := xorFull ^ xorArr
	fmt.Println("\nMissing number using XOR is:", missingNumber)
}