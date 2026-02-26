package sorting

import (
	"reflect"
	"testing"
)

func Test_selectionSort(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "unsorted array",
			input: []int{64, 25, 12, 22, 11},
			want:  []int{11, 12, 22, 25, 64},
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
			input: []int{3, 1, 2, 1},
			want:  []int{1, 1, 2, 3},
		},
		{
			name:  "negative numbers",
			input: []int{-5, 3, -2, 0, 1},
			want:  []int{-5, -2, 0, 1, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			got := selectionSort(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("selectionSort() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark_selectionSort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		arr := []int{64, 25, 12, 22, 11, 45, 67, 23, 89, 34}
		selectionSort(arr)
	}
}

