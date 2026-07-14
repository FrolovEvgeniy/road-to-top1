package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5}
	result := twoSum(nums, 55)

	fmt.Println(result)
}

func twoSum(nums []int, target int) []int {
	result := []int{}
	isGetResult := false
	for i := 0; i < len(nums); i++ {
		for j := 0; j < len(nums); j++ {
			if i == j {
				continue
			}

			sum := nums[i] + nums[j]
			if sum == target {
				result = append(result, i, j)
				isGetResult = true
				break
			}
		}

		if isGetResult {
			break
		}
	}

	return result
}
