package main

import "fmt"

func main() {
	//fmt.Println(isSubsequence("abc", "ahbgdc"))
	//fmt.Println(isSubsequence("axc", "ahbgdc"))
	fmt.Println(isSubsequence("aaaaaa", "bbaaaa"))
}

func isSubsequence(s string, t string) bool {
	if len(s) > len(t) {
		return false
	}
	i, j := 0, 0
	for i < len(s) && j < len(t) {
		if s[i] == t[j] {
			i++
		}
		j++
	}
	return i == len(s)
}
