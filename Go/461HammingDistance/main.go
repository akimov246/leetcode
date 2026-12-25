package main

import "fmt"

func main() {
	fmt.Println(hammingDistance(1, 4))
}

func hammingDistance(x int, y int) int {
	result := 0
	for x != 0 || y != 0 {
		xLastBit := x & 1
		x >>= 1
		yLastBit := y & 1
		y >>= 1
		if xLastBit != yLastBit {
			result++
		}
	}
	return result
}
