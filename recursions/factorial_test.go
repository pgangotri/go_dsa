package recursions

import "testing"

func Test_factorial(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "factorial of 1", input: 1, want: 1},
		{name: "factorial of 2", input: 2, want: 2},
		{name: "factorial of 3", input: 3, want: 6},
		{name: "factorial of 4", input: 4, want: 24},
		{name: "factorial of 5", input: 5, want: 120},
		{name: "factorial of 6", input: 6, want: 720},
		{name: "factorial of 7", input: 7, want: 5040},
		{name: "factorial of 10", input: 10, want: 3628800},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := factorial(tt.input); got != tt.want {
				t.Errorf("factorial(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func Benchmark_factorial(b *testing.B) {
	for i := 0; i < b.N; i++ {
		factorial(10)
	}
}
