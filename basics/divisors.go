package basics

import (
	"fmt"
	"math"
)

// Time-Complexity: O(sqrt(N))
// Space-Complexity: O(1)
func getAllDivisors(n int) {
	sqRt := int(math.Sqrt(float64(n)))

	for i := 1; i <= sqRt; i++ {
		remainder := n % i
		if remainder == 0 {
			quotient := n / i
			fmt.Println(i)
			if quotient != i {
				fmt.Println(n / i)
			}
		}
	}
}

func PrintDivisors() {
	getAllDivisors(35)
}
