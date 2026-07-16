package main

import "fmt"

func main() {
	testStr := "{([[)}"

	result := isValid(testStr)

	fmt.Print(result)
}

func isValid(s string) bool {
	if len(s)%2 != 0 {
		return false
	}

	openClosedMap := map[rune]rune{'{': '}', '[': ']', '(': ')'}
	runes := []rune(s)
	index := 0

	for len(runes) > 0 {
		if val, ok := openClosedMap[runes[index]]; ok {
			if len(runes) == index+1 {
				return false
			}

			if runes[index+1] == val {
				runes = append(runes[:index], runes[index+2:]...)
				index = 0
			} else {
				index += 1
			}
		} else {
			return false
		}
	}

	return true
}
