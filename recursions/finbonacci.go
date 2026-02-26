package recursions

import "fmt"

// Time-Complexity : O(2^N)
func printFibonacci(n int) int {
	if n <= 1 {
		return n
	}
	start := printFibonacci(n - 1) 
	end :=  printFibonacci(n - 2)
	return start + end
}

func Fibonacci() {
	for i := 0 ; i < 5; i++ {
		res := printFibonacci(i);
		fmt.Printf("\nFabonacci: %d", res)
	}
}