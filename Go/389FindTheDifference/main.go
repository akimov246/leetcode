package main

import "fmt"

func main() {
	fmt.Println(findTheDifference("abcd", "abcde"))
}

func findTheDifference(s string, t string) byte {
	xor := 0
	for _, char := range s {
		xor ^= int(char)
	}
	for _, char := range t {
		xor ^= int(char)
	}
	return byte(xor)
}
