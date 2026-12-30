package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println(findComplement(5))
	fmt.Println(findComplement(2))
}

func findComplement(num int) int {
	if num == 0 {
		return 1
	}
	mask := 1
	for mask <= num {
		mask <<= 1
	}
	return (mask - 1) ^ num
}
