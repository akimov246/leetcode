package main

import (
	"fmt"
)

func main() {
	fmt.Println(isPowerOfFour(16))
	fmt.Println(isPowerOfFour(5))
	fmt.Println(isPowerOfFour(1))
}

func isPowerOfFour(n int) bool {
	if !(n >= 1 && n&(n-1) == 0) {
		return false
	}
	shifts := 0
	for n != 0 {
		shifts++
		n >>= 1
	}
	return shifts%2 == 1
}
