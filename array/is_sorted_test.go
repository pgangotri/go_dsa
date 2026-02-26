package array

import "testing"

func Test_checkForSortedArr(t *testing.T) {
	tests := []struct {
		name string
		arr  []int
		want bool
	}{
		{name: "sorted ascending", arr: []int{1, 2, 3, 4, 5}, want: true},
		{name: "not sorted", arr: []int{2, 3, 4, 5, 0}, want: false},
		{name: "empty array", arr: []int{}, want: true},
		{name: "single element", arr: []int{5}, want: true},
		{name: "two elements sorted", arr: []int{1, 2}, want: true},
		{name: "two elements unsorted", arr: []int{2, 1}, want: false},
		{name: "with duplicates sorted", arr: []int{1, 2, 2, 3, 3}, want: true},
		{name: "all same", arr: []int{5, 5, 5, 5}, want: true},
		{name: "negative numbers sorted", arr: []int{-5, -3, -1, 0, 2}, want: true},
		{name: "unsorted in middle", arr: []int{1, 2, 5, 3, 4}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkForSortedArr(tt.arr); got != tt.want {
				t.Errorf("checkForSortedArr(%v) = %v, want %v", tt.arr, got, tt.want)
			}
		})
	}
}

