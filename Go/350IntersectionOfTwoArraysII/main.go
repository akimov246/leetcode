package main

import "fmt"

func main() {
	fmt.Println(intersect([]int{1, 2, 2, 1}, []int{2, 2}))
}

func intersect(nums1 []int, nums2 []int) []int {
	counter := make(map[int]int)
	intersection := make([]int, 0)
	for _, n := range nums1 {
		counter[n]++
	}
	for _, n := range nums2 {
		if counter[n] != 0 {
			intersection = append(intersection, n)
			counter[n]--
		}
	}
	return intersection
}
