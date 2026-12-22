package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(findDisappearedNumbers([]int{4, 3, 2, 7, 8, 2, 3, 1}))
	fmt.Println(findDisappearedNumbers([]int{1, 1}))
}

func findDisappearedNumbers(nums []int) []int {
	disappeared := make([]int, 0, len(nums))
	for _, v := range nums {
		if v < 0 {
			v *= -1
		}
		idx := v - 1
		if nums[idx] > 0 {
			nums[idx] *= -1
		}
	}
	for i, v := range nums {
		if v > 0 {
			disappeared = append(disappeared, i+1)
		}
	}
	return disappeared
}
