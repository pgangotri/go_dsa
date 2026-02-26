package array

import (
	"reflect"
	"testing"
)

func Test_moveZerosToEnd(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "mixed zeros and non-zeros",
			input: []int{0, 9, 6, 0, 2, 1, 0, 4, 0, 0, 1, 0},
			want:  []int{9, 6, 2, 1, 4, 1, 0, 0, 0, 0, 0, 0},
		},
		{
			name:  "no zeros",
			input: []int{1, 2, 3, 4, 5},
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "all zeros",
			input: []int{0, 0, 0, 0},
			want:  []int{0, 0, 0, 0},
		},
		{
			name:  "zeros at start",
			input: []int{0, 0, 1, 2, 3},
			want:  []int{1, 2, 3, 0, 0},
		},
		{
			name:  "zeros at end",
			input: []int{1, 2, 3, 0, 0},
			want:  []int{1, 2, 3, 0, 0},
		},
		{
			name:  "empty array",
			input: []int{},
			want:  []int{},
		},
		{
			name:  "single zero",
			input: []int{0},
			want:  []int{0},
		},
		{
			name:  "single non-zero",
			input: []int{5},
			want:  []int{5},
		},
		{
			name:  "alternating",
			input: []int{0, 1, 0, 2, 0, 3},
			want:  []int{1, 2, 3, 0, 0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			got := moveZerosToEnd(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("moveZerosToEnd() = %v, want %v", got, tt.want)
			}
		})
	}
}

