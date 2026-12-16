package main

import "fmt"

func main() {
	fmt.Println(longestPalindrome("abccccdd"))
}

func longestPalindrome(s string) int {
	result := 0
	one := 0
	counter := make(map[rune]int)
	for _, char := range s {
		counter[char]++
	}
	for _, amount := range counter {
		if amount%2 == 0 {
			result += amount
		} else {
			result += amount - 1
			one = 1
		}
	}
	return result + one
}
