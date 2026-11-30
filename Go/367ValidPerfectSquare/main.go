package main

import "fmt"

func main() {
	fmt.Println(isPerfectSquare(16))
	fmt.Println(isPerfectSquare(14))
}

func isPerfectSquare(num int) bool {
	l := 1
	r := num
	for l <= r {
		m := (l + r) / 2
		square := m * m
		if square == num {
			return true
		}
		if square < num {
			l = m + 1
		} else {
			r = m - 1
		}
	}
	return false
}
