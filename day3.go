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

func sum(ns []int) int {
	var result = 0
	for _, n := range ns {
		result += n
	}
	return result
}

func solve_part1(filename string) int {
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
	return sum(joltages)
}

func maxFrom(searchRange string) (int, int) {
	var imax, max = 0, 0
	for i, char := range strings.Split(searchRange, "") {
		value, _ := strconv.Atoi(char)
		if value > max {
			max = value
			imax = i
		}
	}
	return imax, max
}

func buildNumber(digits []int) int {
	var result = 0
	for _, n := range digits {
		result = result * 10 + n
	}
	return result
}

func solve_part2(filename string) int {
	batteryBanks := parse(filename)
	var joltages []int
	for _, bank := range batteryBanks {
		var resultDigits []int
		var i, x, y = 0, 0, len(bank) - 11

		for i=0; i<12; i++ {
			var searchRange = bank[x:y]
			imax, mx := maxFrom(searchRange)
		        resultDigits = append(resultDigits, mx)
			x = x + imax + 1
			y++
		}
		joltages = append(joltages, buildNumber(resultDigits))
	}
	return sum(joltages)
}

func main() {
	fmt.Printf("Day 3 Part 1 [test data] = %d\n", solve_part1("data/day3_test.txt"))
	fmt.Printf("Day 3 Part 1 [real data] = %d\n", solve_part1("data/day3.txt"))

	fmt.Printf("Day 3 Part 2 [test data] = %d\n", solve_part2("data/day3_test.txt"))
	fmt.Printf("Day 3 Part 2 [real data] = %d\n", solve_part2("data/day3.txt"))
}
