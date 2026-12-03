package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("test.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var input [][]string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		row := strings.Split(line, "")
		input = append(input, row)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	rows := len(input)
	cols := len(input[0])

	for _, row := range input {
		if len(row) != cols {
			log.Fatal("all rows in test.txt must have the same length")
		}
	}

	count := 0
	maxSize := rows
	maxSize = min(cols, maxSize)

	for sq := 2; sq <= maxSize; sq++ {
		for row := 0; row+sq <= rows; row++ {
			for col := 0; col+sq <= cols; col++ {
				lastRow := row + sq - 1
				lastCol := col + sq - 1

				if input[row][col] == "#" &&
					input[row][lastCol] == "#" &&
					input[lastRow][col] == "#" &&
					input[lastRow][lastCol] == "#" {
					count++
				}
			}
		}
	}

	fmt.Println("Count:", count)
}
