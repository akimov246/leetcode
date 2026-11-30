package main

import "fmt"

func main() {
	fmt.Println(canConstruct("aa", "aab"))
}

func canConstruct(ransomNote string, magazine string) bool {
	if len(ransomNote) > len(magazine) {
		return false
	}
	letters := make(map[rune]int)
	for _, letter := range magazine {
		letters[letter]++
	}
	for _, letter := range ransomNote {
		if letters[letter] == 0 {
			return false
		}
		letters[letter]--
	}
	return true
}
