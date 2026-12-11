package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(readBinaryWatch(1))
}

func readBinaryWatch(turnedOn int) []string {
	possibleTimes := make([]string, 0)
	for h := range 12 {
		hOn := countOnes(h)
		for m := range 60 {
			mOn := countOnes(m)
			if hOn+mOn == turnedOn {
				hString := strconv.Itoa(h)
				mString := fmt.Sprintf("%02d", m)
				possibleTimes = append(possibleTimes, hString+":"+mString)
			}
		}
	}
	return possibleTimes
}

func countOnes(n int) int {
	counter := 0
	for n != 0 {
		counter++
		n &= (n - 1)
	}
	return counter
}
