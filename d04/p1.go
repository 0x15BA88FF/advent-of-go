package main

import (
	"fmt"
	"os"
	"strings"
)

func buildGrid(lines []string, y, x int) [3][3]rune {
	var grid [3][3]rune
	for gy := 0; gy < 3; gy++ {
		for gx := 0; gx < 3; gx++ {
			yy, xx := y+gy-1, x+gx-1
			if yy < 0 || yy >= len(lines) || xx < 0 || xx >= len(lines[yy]) {
				grid[gy][gx] = '.'
			} else {
				grid[gy][gx] = rune(lines[yy][xx])
			}
		}
	}
	return grid
}

func main() {
	data, _ := os.ReadFile("input.txt")
	lines := strings.Split(string(data), "\n")

	total := 0

	for y := range lines {
		for x := range lines[y] {
			grid := buildGrid(lines, y, x)
			if grid[1][1] != '@' {
				continue
			}

			count := 0
			for _, v := range append(append(grid[0][:], grid[1][:]...), grid[2][:]...) {
				if v == '@' {
					count++
				}
			}

			if count <= 4 {
				total++
			}
		}
	}

	fmt.Println(total)
}
