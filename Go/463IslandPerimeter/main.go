package main

import "fmt"

func main() {
	fmt.Println(islandPerimeter([][]int{
		{0, 1, 0, 0},
		{1, 1, 1, 0},
		{0, 1, 0, 0},
		{1, 1, 0, 0},
	}))
}

func islandPerimeter(grid [][]int) int {
	perimeter := 0
	for i := range len(grid) {
		for j := range len(grid[i]) {
			if grid[i][j] == 1 {
				perimeter += 4
				if i-1 >= 0 && grid[i-1][j] == 1 {
					perimeter--
				}
				if j+1 < len(grid[i]) && grid[i][j+1] == 1 {
					perimeter--
				}
				if i+1 < len(grid) && grid[i+1][j] == 1 {
					perimeter--
				}
				if j-1 >= 0 && grid[i][j-1] == 1 {
					perimeter--
				}
			}
		}
	}
	return perimeter
}
