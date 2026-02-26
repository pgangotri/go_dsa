package hash

import "fmt"

// countFrequency counts the frequency of elements using a brute-force approach.
// Time Complexity: O(n²)
// Space Complexity: O(n)
func countFrequency(arr []int) map[int]int {
	freqMap := make(map[int]int)
	visited := make([]bool, len(arr))

	for i := 0; i < len(arr); i++ {
		if visited[i] {
			continue
		}

		count := 1
		for j := i + 1; j < len(arr); j++ {
			if arr[i] == arr[j] {
				count++
				visited[j] = true
			}
		}
		freqMap[arr[i]] = count
	}
	return freqMap
}

// freqCountUsingHash counts frequency using a hash map.
// Time Complexity: O(n)
// Space Complexity: O(k) where k is unique elements
func freqCountUsingHash(arr []int) map[int]int {
	freqMap := make(map[int]int)
	for i := 0; i < len(arr); i++ {
		freqMap[arr[i]]++
	}
	return freqMap
}

// CountFrequencyOfElements is the exported wrapper
func CountFrequencyOfElements() {
	arr := []int{2, 3, 2, 4, 3}
	freqMap := countFrequency(arr)
	for k, v := range freqMap {
		fmt.Printf("\nFreq count of %d is %d", k, v)
	}
}

// FreqCountUsingHash is the exported wrapper
func FreqCountUsingHash() {
	arr := []int{2, 3, 2, 4, 3}
	fmt.Println("\nFrequency of elements are:", freqCountUsingHash(arr))
}
