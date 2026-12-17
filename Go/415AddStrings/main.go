package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println(addStrings("11", "123"))
	fmt.Println(addStrings("456", "77"))
	fmt.Println(addStrings("9", "1"))
	fmt.Println(addStrings("6994", "36"))
	fmt.Println(addStrings("98", "9"))
}

func addStrings(num1 string, num2 string) string {
	result := make([]int, max(len(num1), len(num2))+1)
	resultIdx := len(result) - 1
	for i, j := len(num1)-1, len(num2)-1; i >= 0 || j >= 0; i, j = i-1, j-1 {
		a := 0
		b := 0
		if i >= 0 {
			a = int(num1[i] - '0')
		}
		if j >= 0 {
			b = int(num2[j] - '0')
		}
		c := a + b + result[resultIdx]
		current := c % 10
		carryOne := c / 10
		result[resultIdx] = current
		result[resultIdx-1] += carryOne
		resultIdx--
	}

	if result[0] == 0 {
		result = result[1:]
	}
	var resultStringBuilder strings.Builder
	for _, value := range result {
		resultStringBuilder.WriteString(strconv.Itoa(value))
	}
	return resultStringBuilder.String()
}
