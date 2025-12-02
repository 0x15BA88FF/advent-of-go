package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	var dial int = 50
	var zeroCrosses uint = 0

	for scanner.Scan() {
		k0 := 0
		line := scanner.Text()
		direction := line[0]
		delta, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}

		if direction == 'L' {
			k0 = dial % 100
			dial = (dial - delta) % 100
			if dial < 0 {
				dial += 100
			}
		} else {
			k0 = (100 - dial) % 100
			dial = (dial + delta) % 100
		}

		if k0 == 0 {
			k0 = 100
		}
		if delta >= k0 {
			zeroCrosses += 1 + uint((delta-k0)/100)
		}
	}

	fmt.Println(zeroCrosses)
}
