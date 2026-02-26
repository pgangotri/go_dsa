package array

import "fmt"

// Roate matrix by 90 degree in clockwise direction
// Time Complexity: O(M*N)
// Space Complexity: O(M*N)

func RotateMatrix() {
	arr := [][]int{}
	arr = append(arr, []int{1, 2, 3, 1})
	arr = append(arr, []int{4, 5, 6, 2})
	arr = append(arr, []int{7, 8, 9, 3})

	m := len(arr)
	n := len(arr[0])

	result := make([][]int, n)
	for i := range result {
		result[i] = make([]int, m)
	}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			result[j][m-i-1] = arr[i][j]
		}
	}
	fmt.Println("Result:", result)
}

// Alternate approach: Transpose + Reverse each row
// Time Complexity: O(N^2)
// Space Complexity: O(1)

func RotateMatrixAlt() {
	arr := [][]int{}
	arr = append(arr, []int{1, 2, 3, 1})
	arr = append(arr, []int{4, 5, 6, 2})
	arr = append(arr, []int{7, 8, 9, 3})

	m := len(arr)
	n := len(arr[0])

	// Transpose
	for i := 0; i < m; i++ {
		for j := i; j < n; j++ {
			arr[i][j], arr[j][i] = arr[j][i], arr[i][j]
		}
	}

	// Reverse each row
	for i := 0; i < m; i++ {
		for j := 0; j < n/2; j++ {
			arr[i][j], arr[i][n-j-1] = arr[i][n-j-1], arr[i][j]
		}
	}

	fmt.Println("Result after transpose and reverse:", arr)
}
