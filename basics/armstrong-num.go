package basics

import "fmt"

func checkIfArmstrongNum(num int) bool {
	temp := num
	sum := 0
	for temp > 0 {
		c := temp % 10
		temp = temp / 10
		sum = sum + (c * c * c)
	}
	return sum == num
}

func ArmstrongNumber() {
	fmt.Println("Num is Armstrong Number::", checkIfArmstrongNum(1))
}
