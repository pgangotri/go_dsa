package array

import (
	"fmt"
	"math"
)

// Given an array that contains only 1 and 0
// return the count of maximum consecutive ones in the array.
func FindMaxConsecutive() {
	arr := []int{0, 0, 1, 0, 0, 0}
	result := 0
	currCon := 0
	for i := 1; i < len(arr); i++ {
		if arr[i-1] == arr[i] && arr[i] == 1 {
			currCon++
			result = int(math.Max(float64(result), float64(currCon)))
		} else {
			currCon = 0
		}
	}
	fmt.Println("\nMax consecutive elem count:", result)
}
