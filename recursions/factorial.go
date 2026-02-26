package recursions

import "fmt"

func factorial(num int) int {
	if num == 1 {
		return 1
	}
	return num * factorial(num-1)
}

func Factorial() {
	fmt.Printf("\nFactorial of %d:%d", 4, factorial(4))
}
