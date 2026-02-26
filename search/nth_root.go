package search

import "fmt"

func nthRoot(n int, m int) int {
	low := 1
	high := m

	for low <= high {
		mid := low + (high-low)/2

		ans := 1
		for i := 0; i < n; i++ {
			ans = ans * mid
			if ans > m {
				break
			}
		}
		if ans == m {
			return mid
		} else if ans < m {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return -1
}

func DemoNthRoot() {
	fmt.Println("Nth root of 27 is:", nthRoot(3, 27))
}
