package basics

import (
	"fmt"
	"math"
)

// Given an integer N, check whether it is prime or not.
// A prime number is a number that is only divisible by 1 and itself and the total number of divisors is 2.

func isPrimeNumber(input int) bool {
	sqRt := int(math.Sqrt(float64(input)))

	for i := 2; i <=sqRt; i++ {
		if input % i == 0 {
			return false
		}
	}
	return true
}

func CheckForPrime() {
	input := 39
	fmt.Printf("Is %d prime: %t", input, isPrimeNumber(input))
}