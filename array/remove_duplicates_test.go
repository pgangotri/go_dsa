package array

import "testing"

func Test_removeDuplicates(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  int
	}{
		{
			name:  "array with duplicates",
			input: []int{1, 2, 2, 2, 3, 3, 4, 5},
			want:  5,
		},
		{
			name:  "no duplicates",
			input: []int{1, 2, 3, 4, 5},
			want:  5,
		},
		{
			name:  "all same",
			input: []int{1, 1, 1, 1},
			want:  1,
		},
		{
			name:  "single element",
			input: []int{1},
			want:  1,
		},
		{
			name:  "two elements same",
			input: []int{1, 1},
			want:  1,
		},
		{
			name:  "two elements different",
			input: []int{1, 2},
			want:  2,
		},
		{
			name:  "larger array",
			input: []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4},
			want:  5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			if got := removeDuplicates(input); got != tt.want {
				t.Errorf("removeDuplicates() = %v, want %v", got, tt.want)
			}
		})
	}
}

