package sorting

// partition partitions the array into two parts, one with elements less than the pivot
// and one with elements greater than the pivot. Pivot is the last element of the array.
// It returns the index of the pivot element.
// Time Complexity: O(n)
// Space Complexity: O(1)
func partition(arr []int, low, high int) int {
	pivot := arr[high]
	i := low - 1
	for j := low; j < high-1; j++ {
		if arr[j] < pivot {
			i++
		}
	}
	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

// QuickSort sorts an array using the quick sort algorithm.
// It divides the array into two parts, one with elements less than the pivot
// and one with elements greater than the pivot. Pivot is the last element of the array.
// It then sorts the two parts recursively.
// Time Complexity: O(nlogn) for all cases
// Space Complexity: O(logn)
func quickSort(arr []int, low, high int) []int {
	if low < high {
		pi := partition(arr, low, high)
		quickSort(arr, low, pi-1)
		quickSort(arr, pi+1, high)
	}
	return arr
}

func QuickSort(arr []int) []int {
	return quickSort(arr, 0, len(arr)-1)
}


// Using Pivot as first element
func partitionFirst(arr []int, low, high int) int {
	pivot := arr[low]
	i := low + 1
	for j := low + 1; j <= high; j++ {
		if arr[j] < pivot {
			arr[i], arr[j] = arr[j], arr[i]
			i++
		}
	}
	arr[i-1], arr[low] = arr[low], arr[i-1]
	return i - 1
}