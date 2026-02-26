package hash

import (
	"reflect"
	"testing"
)

func Test_freqCountUsingHash(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  map[int]int
	}{
		{
			name:  "array with duplicates",
			input: []int{2, 3, 2, 4, 3},
			want:  map[int]int{2: 2, 3: 2, 4: 1},
		},
		{
			name:  "no duplicates",
			input: []int{1, 2, 3, 4, 5},
			want:  map[int]int{1: 1, 2: 1, 3: 1, 4: 1, 5: 1},
		},
		{
			name:  "all same",
			input: []int{5, 5, 5, 5},
			want:  map[int]int{5: 4},
		},
		{
			name:  "single element",
			input: []int{7},
			want:  map[int]int{7: 1},
		},
		{
			name:  "empty array",
			input: []int{},
			want:  map[int]int{},
		},
		{
			name:  "with negative numbers",
			input: []int{-1, 2, -1, 3, 2},
			want:  map[int]int{-1: 2, 2: 2, 3: 1},
		},
		{
			name:  "with zeros",
			input: []int{0, 1, 0, 2, 0},
			want:  map[int]int{0: 3, 1: 1, 2: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := freqCountUsingHash(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("freqCountUsingHash() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_countFrequency(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  map[int]int
	}{
		{
			name:  "array with duplicates",
			input: []int{2, 3, 2, 4, 3},
			want:  map[int]int{2: 2, 3: 2, 4: 1},
		},
		{
			name:  "no duplicates",
			input: []int{1, 2, 3},
			want:  map[int]int{1: 1, 2: 1, 3: 1},
		},
		{
			name:  "all same",
			input: []int{5, 5, 5},
			want:  map[int]int{5: 3},
		},
		{
			name:  "single element",
			input: []int{7},
			want:  map[int]int{7: 1},
		},
		{
			name:  "empty array",
			input: []int{},
			want:  map[int]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countFrequency(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("countFrequency() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark_freqCountUsingHash(b *testing.B) {
	arr := []int{2, 3, 2, 4, 3, 5, 6, 7, 8, 9, 1, 2, 3, 4, 5}
	for i := 0; i < b.N; i++ {
		freqCountUsingHash(arr)
	}
}

func Benchmark_countFrequency(b *testing.B) {
	arr := []int{2, 3, 2, 4, 3, 5, 6, 7, 8, 9, 1, 2, 3, 4, 5}
	for i := 0; i < b.N; i++ {
		countFrequency(arr)
	}
}

