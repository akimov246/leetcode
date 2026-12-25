package main

import (
	"fmt"
)

func main() {
	fmt.Println(repeatedSubstringPattern("abab"))
	fmt.Println(repeatedSubstringPattern("aba"))
	fmt.Println(repeatedSubstringPattern("abcabcabcabc"))
	fmt.Println(repeatedSubstringPattern("abaababaab"))
}

func repeatedSubstringPattern(s string) bool {
outer:
	for i := 1; i < len(s); i++ {
		if len(s)%i != 0 {
			continue
		}
		for j := i; j <= len(s)-i; j += i {
			if s[j-i:j] != s[j:j+i] {
				continue outer
			}
		}
		return true
	}
	return false
}
