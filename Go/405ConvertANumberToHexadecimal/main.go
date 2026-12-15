package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	fmt.Println(toHex(26))
	fmt.Println(toHex(-1))
	fmt.Println(toHex(-10))
}

var decHexMap = map[int]rune{
	10: 'a',
	11: 'b',
	12: 'c',
	13: 'd',
	14: 'e',
	15: 'f',
}

func toHex(num int) string {
	if num == 0 {
		return "0"
	}
	if num < 0 {
		num = int(math.Pow(2, 32)) + num
	}
	mod := 16
	numHex := ""
	for num != 0 {
		rfd := num % mod
		if value, exists := decHexMap[rfd]; exists {
			numHex = string(value) + numHex
		} else {
			numHex = strconv.Itoa(rfd) + numHex
		}
		num /= mod
	}

	return numHex
}
