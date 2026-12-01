package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Val struct {
	num   int
	count int
}

func main() {
	file, err := os.Open("file.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	mpp := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("bad line %q: %v", line, err)
		}

		mpp[n]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	val := []Val{}
	for num, c := range mpp {
		val = append(val, Val{num, c})
	}

	sort.Slice(val, func(i, j int) bool {
		return val[i].count < val[j].count // highest count first
	})
	ans := 1
	for i := 0; i < 3 && i < len(val); i++ {
		ans *= val[i].num
	}
	fmt.Println(ans)
}
