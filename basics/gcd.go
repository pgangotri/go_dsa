package basics

import "fmt"

// The Euclidean Algorithm is a method for finding the greatest common divisor of two numbers.
// It operates on the principle that the GCD of two numbers remains the same
// even if the smaller number is subtracted from the larger number.

// Time-Complexity: O(min(n1,n2))

func calculateGCD(n1 int, n2 int) int {
	for n1 > 0 && n2 > 0 {
		if n1 > n2 {
			n1 = n1 % n2;
		} else {
			n2 = n2 % n1
		}
	}
	if n1 == 0 {
		return n2
	}
	return n1;
}

func GetGCD() {
	fmt.Println("GCD ::", calculateGCD(3,5))
}