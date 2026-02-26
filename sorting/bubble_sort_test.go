package sorting

import (
	"reflect"
	"testing"
)

func Test_bubbleSort(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "unsorted array",
			input: []int{64, 34, 25, 12, 22, 11, 90},
			want:  []int{11, 12, 22, 25, 34, 64, 90},
		},
		{
			name:  "already sorted",
			input: []int{1, 2, 3, 4, 5},
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "reverse sorted",
			input: []int{5, 4, 3, 2, 1},
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "single element",
			input: []int{42},
			want:  []int{42},
		},
		{
			name:  "empty array",
			input: []int{},
			want:  []int{},
		},
		{
			name:  "with duplicates",
			input: []int{3, 1, 4, 1, 5, 9, 2, 6, 5},
			want:  []int{1, 1, 2, 3, 4, 5, 5, 6, 9},
		},
		{
			name:  "negative numbers",
			input: []int{-3, 5, -1, 0, 2},
			want:  []int{-3, -1, 0, 2, 5},
		},
		{
			name:  "all same elements",
			input: []int{7, 7, 7, 7},
			want:  []int{7, 7, 7, 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to avoid modifying test data
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			got := bubbleSort(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("bubbleSort() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark_bubbleSort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		arr := []int{64, 34, 25, 12, 22, 11, 90, 45, 67, 23}
		bubbleSort(arr)
	}
}
