package basics

import "testing"

func Test_checkIfArmstrongNum(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  bool
	}{
		{name: "armstrong - 153", input: 153, want: true},
		{name: "armstrong - 370", input: 370, want: true},
		{name: "armstrong - 371", input: 371, want: true},
		{name: "armstrong - 407", input: 407, want: true},
		{name: "single digit - 1", input: 1, want: true},
		{name: "single digit - 0", input: 0, want: true},
		{name: "not armstrong - 123", input: 123, want: false},
		{name: "not armstrong - 100", input: 100, want: false},
		{name: "not armstrong - 200", input: 200, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkIfArmstrongNum(tt.input); got != tt.want {
				t.Errorf("checkIfArmstrongNum(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
