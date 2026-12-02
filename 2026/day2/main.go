package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("file.txt")
	if err != nil {
		log.Fatalf("file opening error: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var test string
	for scanner.Scan() {
		test = strings.TrimSpace(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading file: %v", err)
	}

	fmt.Println(solve(test))
}

func solve(input string) int {
	order := "roygbv"
	pos := 0
	ans := 0

	for _, ch := range input {
		// keep walking forward until we land on the wanted color
		for {
			pos = (pos + 1) % 6
			ans++ // count the step

			if rune(order[pos]) == ch {
				break
			}
		}
	}

	return ans
}
