package main

import "fmt"

func main() {
	fmt.Println(intersection([]int{4, 9, 5}, []int{9, 4, 9, 8, 4}))
}

func intersection(nums1 []int, nums2 []int) []int {
	set := make(map[int]bool)
	intersection := make([]int, 0)
	for _, n := range nums1 {
		set[n] = false
	}
	for _, n := range nums2 {
		if value, ok := set[n]; !value && ok {
			intersection = append(intersection, n)
			set[n] = true
		}
	}
	return intersection
}
