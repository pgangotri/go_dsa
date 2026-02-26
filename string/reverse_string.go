package string

import "fmt"

func ReverseString() {
	s := "This is the string to be reversed"
	size := len(s)
	res := ""
	currWord := ""

	for i := size - 1; i >= 0; i-- {
		char := string(s[i])
		if char == " " {
			if currWord != "" {
				if res != "" {
					res = res + " "
				}
				res = res + currWord
				currWord = ""
			}
		} else {
			currWord = char + currWord
		}
	}
	if currWord != "" {
		if res != "" {
            res = res + " "
        }
        res = res + currWord
	}
	fmt.Println("After reversing words:", res)
}
