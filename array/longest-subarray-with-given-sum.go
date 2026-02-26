package array

import (
	"fmt"
	"math"
)

// N= 4, SUM = 6, arr = [2,3,1,5] , result = [2,3,1]

// map { 2: 0, 5: 1, 6: 2, 11: 3 }

func checkForSubArr(start int, arr []int, k int) (int, int) {
	sum := 0
	for i := start; i < len(arr); i++ {
		num := arr[i]
		currSum := sum + num
		if currSum < k {
			sum += num
			continue
		}
		if currSum > k {
			return 0, 0
		}
		return start, i + 1
	}
	return 0, 0
}

// Brute Force Time Complexity O(n2)
func LongestSubArrWithGivenSum() {
	arr := []int{2, 3, 1, 5}
	result := []int{}
	k := 6

	for i := 0; i < len(arr); i++ {
		start, end := checkForSubArr(i, arr, k)

		if (end - start) > len(result) {
			result = arr[start:end]
		}
	}
	fmt.Printf("\nLongest subArr with sum %d is %v", k, result)
}

// Optimized
// Time Complexity O(n)
// Space Complexity O(n)

func GetLargestSubArrLength() {
	arr := []int{2, 0, 2, 0, 3, -1}
	k := 4

	sum := 0
	sumMap := make(map[int]int)
	maxLength := 0

	for i := 0; i < len(arr); i++ {
		sum = sum + arr[i]
		if sum == k {
			maxLength = int(math.Max(float64(maxLength), float64(i+1)))
		}

		if val, ok := sumMap[sum-k]; ok {
			maxLength = int(math.Max(float64(maxLength), float64(i-val)))
		}

		if _, ok := sumMap[sum]; !ok {
			sumMap[sum] = i
		}
	}
	fmt.Println("\nLongest subarr with sum::", maxLength)
}

// Using two pointers
// Time Complexity O(n)
// Space Complexity O(1)

func LongestSubArrWithGivenSumTwoPointer() {
	arr := []int{2, 0, 2, 0, 3, -1}
	k := 4

	var (
		left   = 0
		right  = 0
		sum    = arr[0]
		maxLen = 0
	)

	for right < len(arr) {
		for left <= right && sum > k {
			sum -= arr[left]
			left++
		}

		if sum == k {
			maxLen = max(maxLen, right-left+1)
		}

		right++
		if right < len(arr) {
			sum += arr[right]
		}
	}
	fmt.Println("\nLongest subarr with sum using two pointer::", maxLen)
}
