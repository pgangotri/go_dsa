package basics

import "testing"

func Test_calculateGCD(t *testing.T) {
	tests := []struct {
		name string
		n1   int
		n2   int
		want int
	}{
		{name: "gcd of 12 and 8", n1: 12, n2: 8, want: 4},
		{name: "gcd of 3 and 5 (coprime)", n1: 3, n2: 5, want: 1},
		{name: "gcd of 48 and 18", n1: 48, n2: 18, want: 6},
		{name: "gcd of 100 and 25", n1: 100, n2: 25, want: 25},
		{name: "gcd of same numbers", n1: 7, n2: 7, want: 7},
		{name: "gcd with 1", n1: 1, n2: 15, want: 1},
		{name: "gcd of large numbers", n1: 270, n2: 192, want: 6},
		{name: "gcd reversed order", n1: 8, n2: 12, want: 4},
		{name: "gcd of 56 and 98", n1: 56, n2: 98, want: 14},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := calculateGCD(tt.n1, tt.n2); got != tt.want {
				t.Errorf("calculateGCD(%d, %d) = %v, want %v", tt.n1, tt.n2, got, tt.want)
			}
		})
	}
}

