package main

import (
	"fmt"
	"bufio"
	"os"
	"strings"
	"strconv"
)

func parse(filename string) []string {
	readFile, err := os.Open(filename)

	if err != nil {
		panic(err)
	}
	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)
	var fileLines []string

	for fileScanner.Scan() {
		fileLines = append(fileLines, fileScanner.Text())
	}

	readFile.Close()
	return fileLines
}

func buildJoltage(x string, y string) int {
	xint, _ := strconv.Atoi(x)
        yint, _ := strconv.Atoi(y)
	return xint * 10 + yint
}

func solve(filename string) int {
	batteryBanks := parse(filename)
	var joltages []int
	for _, bank := range batteryBanks {
		var maxJoltage = 0
		batteries := strings.Split(bank, "")
		for i, n := range batteries {
			for _, m := range batteries[i+1:] {
				joltage := buildJoltage(n, m)
				if joltage > maxJoltage { maxJoltage = joltage }
			}
		}
		joltages = append(joltages, maxJoltage)
	}
	var result int
	for _, j := range joltages {
		result += j
	}
	return result
}

func main() {
	fmt.Printf("Day 3 Part 1 [test data] = %d\n", solve("data/day3_test.txt"))
	fmt.Printf("Day 3 Part 1 [real data] = %d\n", solve("data/day3.txt"))
}
