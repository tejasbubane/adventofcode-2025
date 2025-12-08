package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"strconv"
	"github.com/GRbit/go-pcre"
)

func solve(filename string, regex string) int {
	readFile, err := os.Open(filename)

	if err != nil {
		panic(err)
	}
	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)
	var fileLines string

	for fileScanner.Scan() {
		fileLines = fileScanner.Text()
	}

	readFile.Close()

	ranges := strings.Split(fileLines, `,`)
	re, err := pcre.Compile(regex, 0)
	var invalid_ids []int

	for _, r := range ranges {
		minmax := strings.Split(r, `-`)
		min, err := strconv.Atoi(minmax[0])
		if err != nil { panic(err) }
		max, err := strconv.Atoi(minmax[1])
		if err != nil { panic(err) }

		for i := min; i <= max; i++ {
			str := strconv.Itoa(i)
			m := re.NewMatcherString(str, 0)
			if m.Matches {
				invalid_ids = append(invalid_ids, i)
			}
		}
	}
	var result int
	for _, i := range invalid_ids {
		result += i
	}
	return result
}

func main() {
	fmt.Printf("Day 2 Part 1 [test data] = %d\n", solve("data/day2_test.txt", `^(\d+)\1$`))
	fmt.Printf("Day 2 Part 1 [real data] = %d\n", solve("data/day2.txt", `^(\d+)\1$`))

	fmt.Printf("Day 2 Part 2 [test data] = %d\n", solve("data/day2_test.txt", `^(\d+)\1+$`))
	fmt.Printf("Day 2 Part 2 [real data] = %d\n", solve("data/day2.txt", `^(\d+)\1+$`))
}
