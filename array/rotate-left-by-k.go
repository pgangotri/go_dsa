package array

import "fmt"

func rotateLeftByOne(arr []int) []int {
	temp := arr[0]

	for i := 1; i < len(arr); i++ {
		arr[i-1] = arr[i]
	}
	arr[len(arr)-1] = temp
	return arr
}

func Rotate() {
	arr := []int{3, 2, 6, 7, 8}
	fmt.Println("\nArray after rotating left by 1 place:", rotateLeftByOne(arr))
}
