package main

import (
	"bufio"
	"os"
	"fmt"
	"strconv"
)

func solve_part1() int {
	readFile, err := os.Open("data/day1_part1.txt")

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

	var location = 50
	var result = 0

	for _, line := range fileLines {
		var direction string = line[:1]
		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}
		if direction == "L" {
			location = (location - distance) % 100
		} else if direction == "R" {
			location = (location + distance) % 100
		} else {
			fmt.Errorf("Unknown direction %s", direction)
		}
		if location == 0 {
			result = result + 1
		}
	}
	return result
}

func main() {
	fmt.Printf("Part 1 solution = %d\n", solve_part1());
}
