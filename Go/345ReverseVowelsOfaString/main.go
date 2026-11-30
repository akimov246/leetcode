package main

import "fmt"

func main() {
	fmt.Println(reverseVowels("IceCreAm"))
}

func reverseVowels(s string) string {
	runes := []rune(s)
	vowels := map[rune]bool{
		'a': true, 'e': true, 'i': true, 'o': true, 'u': true,
		'A': true, 'E': true, 'I': true, 'O': true, 'U': true,
	}
	i := 0
	j := len(runes) - 1
	for i < j {
		if !vowels[runes[i]] {
			i++
		}
		if !vowels[runes[j]] {
			j--
		}
		if i < j && vowels[runes[i]] && vowels[runes[j]] {
			runes[i], runes[j] = runes[j], runes[i]
			i++
			j--
		}
	}
	return string(runes)
}
