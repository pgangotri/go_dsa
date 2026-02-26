package string

import (
	"math"
	"strings"
)

func MyAtoi(input string) int {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0
	}
	i := 0
	result := 0
	sign := 1
	if s[i] == '-' {
		sign = -1
		i++
	} else if s[i] == '+' {
		i++
	}
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		digit := int(s[i] - '0')
		if result > (math.MaxInt32-digit)/10 { // Checking overflow condition for 32-bit signed integer
			if sign == 1 {
				return math.MaxInt32
			}
			return math.MinInt32
		}
		result = result*10 + digit
		i++
	}
	return result * sign
}
