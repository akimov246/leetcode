package main

import (
	"fmt"
)

func main() {
	fmt.Println(countSegments("Hello, my name is John"))
	fmt.Println(countSegments("Hello"))
	fmt.Println(countSegments("a"))
}

func countSegments(s string) int {
	segmentsCount := 0
	i := 0
	for i < len(s) {
		if s[i] != ' ' {
			segmentsCount++
			if i == len(s)-1 {
				break
			}
			for j := i + 1; j < len(s); j++ {
				if s[j] == ' ' || j == len(s)-1 {
					i = j + 1
					break
				}
			}
		} else {
			i++
		}
	}
	return segmentsCount
}
