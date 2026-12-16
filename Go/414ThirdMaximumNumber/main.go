package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(thirdMax([]int{2, 3, 1}))
}

func thirdMax(nums []int) int {
	first := math.MinInt64
	second := math.MinInt64
	third := math.MinInt64

	for _, n := range nums {
		first = max(first, n)
	}

	for _, n := range nums {
		if n != first {
			second = max(second, n)
		}
	}

	for _, n := range nums {
		if n != first && n != second {
			third = max(third, n)
		}
	}

	if third == math.MinInt64 {
		return first
	}
	return third
}
