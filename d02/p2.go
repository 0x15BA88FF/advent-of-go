package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func checkInvalid(str string) bool {
	for i := 0; i < len(str)/2; i++ {
		invalid := true
		for j := i + 1; j < len(str); j = j + i + 1 {
			a := str[j-i-1 : j]
			if j+i+1 > len(str) {
				invalid = false
				break
			}
			b := str[j : j+i+1]
			if a != b {
				invalid = false
				break
			}
		}
		if invalid {
			return true
		}
	}
	return false
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	invalidIds := 0
	for _, r := range strings.Split(string(data), ",") {
		v := strings.Split(r, "-")
		init, _ := strconv.Atoi(v[0])
		end, _ := strconv.Atoi(v[1])
		for i := init; i <= end; i++ {
			if checkInvalid(strconv.Itoa(i)) {
				invalidIds += i
			}
		}
	}

	fmt.Println(invalidIds)
}
