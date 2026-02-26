package string

import "testing"

func Test_romanToInt(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "III", input: "III", want: 3},
		{name: "IV", input: "IV", want: 4},
		{name: "IX", input: "IX", want: 9},
		{name: "LVIII", input: "LVIII", want: 58},
		{name: "MCMXCIV", input: "MCMXCIV", want: 1994},
		{name: "MMXXIII", input: "MMXXIII", want: 2023},
		{name: "I", input: "I", want: 1},
		{name: "V", input: "V", want: 5},
		{name: "X", input: "X", want: 10},
		{name: "L", input: "L", want: 50},
		{name: "C", input: "C", want: 100},
		{name: "D", input: "D", want: 500},
		{name: "M", input: "M", want: 1000},
		{name: "XL", input: "XL", want: 40},
		{name: "XC", input: "XC", want: 90},
		{name: "CD", input: "CD", want: 400},
		{name: "CM", input: "CM", want: 900},
		{name: "DCCC", input: "DCCC", want: 800},
		{name: "MMMCMXCIX", input: "MMMCMXCIX", want: 3999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := romanToInt(tt.input); got != tt.want {
				t.Errorf("romanToInt(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func Test_intToRoman(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  string
	}{
		{name: "3", input: 3, want: "III"},
		{name: "4", input: 4, want: "IV"},
		{name: "9", input: 9, want: "IX"},
		{name: "58", input: 58, want: "LVIII"},
		{name: "1994", input: 1994, want: "MCMXCIV"},
		{name: "2023", input: 2023, want: "MMXXIII"},
		{name: "1", input: 1, want: "I"},
		{name: "5", input: 5, want: "V"},
		{name: "10", input: 10, want: "X"},
		{name: "50", input: 50, want: "L"},
		{name: "100", input: 100, want: "C"},
		{name: "500", input: 500, want: "D"},
		{name: "1000", input: 1000, want: "M"},
		{name: "40", input: 40, want: "XL"},
		{name: "90", input: 90, want: "XC"},
		{name: "400", input: 400, want: "CD"},
		{name: "900", input: 900, want: "CM"},
		{name: "3999", input: 3999, want: "MMMCMXCIX"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := intToRoman(tt.input); got != tt.want {
				t.Errorf("intToRoman(%d) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

