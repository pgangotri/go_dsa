package recursions

import "testing"

func Test_printFibonacci(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "fib(0)", input: 0, want: 0},
		{name: "fib(1)", input: 1, want: 1},
		{name: "fib(2)", input: 2, want: 1},
		{name: "fib(3)", input: 3, want: 2},
		{name: "fib(4)", input: 4, want: 3},
		{name: "fib(5)", input: 5, want: 5},
		{name: "fib(6)", input: 6, want: 8},
		{name: "fib(7)", input: 7, want: 13},
		{name: "fib(8)", input: 8, want: 21},
		{name: "fib(9)", input: 9, want: 34},
		{name: "fib(10)", input: 10, want: 55},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := printFibonacci(tt.input); got != tt.want {
				t.Errorf("printFibonacci(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func Benchmark_printFibonacci(b *testing.B) {
	for i := 0; i < b.N; i++ {
		printFibonacci(15)
	}
}

