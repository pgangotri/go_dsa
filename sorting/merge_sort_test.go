package sorting

import (
	"reflect"
	"testing"
)

func Test_mergeSort(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "unsorted array",
			input: []int{38, 27, 43, 3, 9, 82, 10},
			want:  []int{3, 9, 10, 27, 38, 43, 82},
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
			input: []int{5, 2, 8, 2, 9, 1, 5},
			want:  []int{1, 2, 2, 5, 5, 8, 9},
		},
		{
			name:  "negative numbers",
			input: []int{-3, 7, -1, 0, 4, -2},
			want:  []int{-3, -2, -1, 0, 4, 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergeSort(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("mergeSort() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_merge(t *testing.T) {
	tests := []struct {
		name  string
		left  []int
		right []int
		want  []int
	}{
		{
			name:  "normal merge",
			left:  []int{1, 3, 5},
			right: []int{2, 4, 6},
			want:  []int{1, 2, 3, 4, 5, 6},
		},
		{
			name:  "left empty",
			left:  []int{},
			right: []int{1, 2, 3},
			want:  []int{1, 2, 3},
		},
		{
			name:  "right empty",
			left:  []int{1, 2, 3},
			right: []int{},
			want:  []int{1, 2, 3},
		},
		{
			name:  "both empty",
			left:  []int{},
			right: []int{},
			want:  []int{},
		},
		{
			name:  "left all smaller",
			left:  []int{1, 2, 3},
			right: []int{4, 5, 6},
			want:  []int{1, 2, 3, 4, 5, 6},
		},
		{
			name:  "right all smaller",
			left:  []int{4, 5, 6},
			right: []int{1, 2, 3},
			want:  []int{1, 2, 3, 4, 5, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := merge(tt.left, tt.right)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("merge() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark_mergeSort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		arr := []int{38, 27, 43, 3, 9, 82, 10, 15, 67, 23}
		mergeSort(arr)
	}
}

