package basics

import "testing"

func Test_countDegits(t *testing.T) {
	tests := []struct {
		name string
		n    int64
		want int
	}{
		{name: "single digit - 5", n: 5, want: 1},
		{name: "single digit - 1", n: 1, want: 1},
		{name: "two digits", n: 42, want: 2},
		{name: "three digits", n: 123, want: 3},
		{name: "large number", n: 10023007, want: 8},
		{name: "power of 10 - 1000", n: 1000, want: 4},
		{name: "power of 10 - 10", n: 10, want: 2},
		{name: "power of 10 - 100", n: 100, want: 3},
		{name: "five digits", n: 12345, want: 5},
		{name: "six digits", n: 999999, want: 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := countDegits(tt.n); got != tt.want {
				t.Errorf("countDegits(%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}

