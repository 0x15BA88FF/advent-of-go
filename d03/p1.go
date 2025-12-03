package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func findLargestJotageIndex(r string) int {
	a := 0

	for i, x := range r {
		prev_jotage, err := strconv.Atoi(string(r[a]))
		if err != nil {
			panic(err)
		}
		jotage, err := strconv.Atoi(string(x))
		if err != nil {
			panic(err)
		}

		if jotage == 9 {
			return i
		}
		if jotage > prev_jotage {
			a = i
		}
	}

	return a
}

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

	total_jotage := 0

	for scanner.Scan() {
		line := scanner.Text()

		a := findLargestJotageIndex(line[:len(line)-1])
		b := findLargestJotageIndex(line[a+1:]) + a + 1

		sum, err := strconv.Atoi(string(line[a]) + string(line[b]))
		if err != nil {
			panic(err)
		}

		total_jotage += sum
	}

	fmt.Println(total_jotage)
}
