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
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(data), "\n")
	totalRemoved := 0

	for {
		removedThisRound := 0

		newLines := make([][]rune, len(lines))
		for i := range lines {
			newLines[i] = []rune(lines[i])
		}

		for y := range lines {
			for x := range lines[y] {

				if lines[y][x] != '@' {
					continue
				}

				grid := buildGrid(lines, y, x)

				count := 0
				for _, v := range append(append(grid[0][:], grid[1][:]...), grid[2][:]...) {
					if v == '@' {
						count++
					}
				}

				if count <= 4 {
					newLines[y][x] = '.'
					removedThisRound++
				}
			}
		}

		if removedThisRound == 0 {
			break
		}

		totalRemoved += removedThisRound

		for i := range lines {
			lines[i] = string(newLines[i])
		}
	}

	fmt.Println(totalRemoved)
}
