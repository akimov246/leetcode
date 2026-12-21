package main

import "fmt"

func main() {
	//fmt.Println(arrangeCoins(5))
	//fmt.Println(arrangeCoins(8))
	fmt.Println(arrangeCoins(3))
}

func arrangeCoins(n int) int {
	completeRows := 0
	for row := 1; row <= n; row++ {
		n -= row
		completeRows++
	}
	return completeRows
}
