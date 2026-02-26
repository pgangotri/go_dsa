package basics

import "testing"

func Test_reverse(t *testing.T) {
	tests := []struct {
		name  string
		input int64
		want  int64
	}{
		{name: "normal number", input: 12345, want: 54321},
		{name: "large number", input: 10023007, want: 70032001},
		{name: "single digit", input: 5, want: 5},
		{name: "two digits", input: 42, want: 24},
		{name: "ends with zeros", input: 1200, want: 21},
		{name: "palindrome", input: 12321, want: 12321},
		{name: "power of 10", input: 1000, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := reverse(tt.input); got != tt.want {
				t.Errorf("reverse(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
