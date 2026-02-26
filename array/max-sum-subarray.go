package array

import (
	"fmt"
)

var arr = []float64{1, 2, 7, -6, 7, -8, 4, 5}

// MaxSubArraySum finds the maximum sum of a contiguous subarray
// in the given array using Kadane's Algorithm.
func MaxSubArraySum() {
	res := arr[0]
	sum := arr[0]

	start := -1
	end := -1
	for i := 1; i < len(arr); i++ {
		currNum := arr[i]
		sum = sum + currNum
		if sum > res {
			res = sum
			end = i
		}
		if sum <= 0 {
			start = i
			sum = 0
		}
	}
	fmt.Println("Max sum subarray is...:", arr[start+1:end+1], res, start, end)
}
