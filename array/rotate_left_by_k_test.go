package array

import (
	"reflect"
	"testing"
)

func Test_rotateLeftByOne(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "normal array",
			input: []int{3, 2, 6, 7, 8},
			want:  []int{2, 6, 7, 8, 3},
		},
		{
			name:  "single element",
			input: []int{5},
			want:  []int{5},
		},
		{
			name:  "two elements",
			input: []int{1, 2},
			want:  []int{2, 1},
		},
		{
			name:  "all same",
			input: []int{5, 5, 5},
			want:  []int{5, 5, 5},
		},
		{
			name:  "larger array",
			input: []int{1, 2, 3, 4, 5, 6, 7},
			want:  []int{2, 3, 4, 5, 6, 7, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			got := rotateLeftByOne(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("rotateLeftByOne() = %v, want %v", got, tt.want)
			}
		})
	}
}

