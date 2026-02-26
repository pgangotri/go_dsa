package sorting

import (
	"reflect"
	"testing"
)

func Test_insertionSort(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "unsorted array",
			input: []int{12, 11, 13, 5, 6},
			want:  []int{5, 6, 11, 12, 13},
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
			input: []int{4, 2, 4, 1, 2},
			want:  []int{1, 2, 2, 4, 4},
		},
		{
			name:  "negative numbers",
			input: []int{-2, 5, -1, 0, 3},
			want:  []int{-2, -1, 0, 3, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			got := insertionSort(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("insertionSort() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark_insertionSort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		arr := []int{12, 11, 13, 5, 6, 45, 67, 23, 89, 34}
		insertionSort(arr)
	}
}

