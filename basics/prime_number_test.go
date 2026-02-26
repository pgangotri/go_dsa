package basics

import "testing"

func Test_isPrimeNumber(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  bool
	}{
		{name: "prime - 2", input: 2, want: true},
		{name: "prime - 3", input: 3, want: true},
		{name: "prime - 5", input: 5, want: true},
		{name: "prime - 7", input: 7, want: true},
		{name: "prime - 11", input: 11, want: true},
		{name: "prime - 13", input: 13, want: true},
		{name: "prime - 17", input: 17, want: true},
		{name: "prime - 19", input: 19, want: true},
		{name: "prime - 23", input: 23, want: true},
		{name: "prime - 97", input: 97, want: true},
		{name: "not prime - 4", input: 4, want: false},
		{name: "not prime - 6", input: 6, want: false},
		{name: "not prime - 8", input: 8, want: false},
		{name: "not prime - 9", input: 9, want: false},
		{name: "not prime - 15", input: 15, want: false},
		{name: "not prime - 21", input: 21, want: false},
		{name: "not prime - 39", input: 39, want: false},
		{name: "not prime - 100", input: 100, want: false},
		{name: "not prime - 49 (7*7)", input: 49, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isPrimeNumber(tt.input); got != tt.want {
				t.Errorf("isPrimeNumber(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

