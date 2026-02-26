package main

import (
	A "problems/array"
	B "problems/basics"
	H "problems/hash"
	R "problems/recursions"
)

func main() {
	B.CountDegits()
	B.ReverseNumber()
	B.CheckIfNumIsPalindrome()
	B.GetGCD()
	B.ArmstrongNumber()
	B.PrintDivisors()
	B.CheckForPrime()

	// Recursions
	R.Factorial()
	R.Fibonacci()

	// Hashing
	H.CountFrequencyOfElements()
	H.FreqCountUsingHash()

	// Array
	A.FindSecondLargestAndSmallest()
	A.IsSorted()
	A.RemoveDuplicates()
	A.Rotate()
	A.RotateArrayByKElemInRight()
	A.MoveZerosToEnd()
	A.FindMissingNumber()
	A.FindMaxConsecutive()
	A.FindUniqueElem()
	A.LongestSubArrWithGivenSum()
	A.GetLargestSubArrLength()
	A.MaxSubArraySum()
	A.SortArray()
	A.MaxProfit()
	A.RotateMatrix()
}
