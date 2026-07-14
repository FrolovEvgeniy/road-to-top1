package main

import "fmt"

func main() {
	num := 121
	result := isPalindrome(num)

	fmt.Println(result)
}

func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}

	res := []int{}
	for x != 0 {
		num := x % 10
		x = x / 10
		res = append(res, num)
	}

	lenRes := len(res)
	isPal := true
	for i := 0; i < len(res)/2; i++ {
		lenRes -= 1
		if res[i] != res[lenRes] {
			isPal = false
			break
		}
	}

	return isPal
}
