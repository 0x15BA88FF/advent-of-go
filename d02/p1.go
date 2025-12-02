package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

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
			str := strconv.Itoa(i)
			if str[:len(str)/2] == str[len(str)/2:] {
				invalidIds += i
			}
		}
	}

	fmt.Println(invalidIds)
}
