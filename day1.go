package main

import (
	"bufio"
	"os"
	"fmt"
	"strconv"
)

func mod(x int, d int) int {
	x %= d
	if x >= 0 { return x } else { return d + x }
}

func solve_part1(filename string) int {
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

func solve_part2(filename string) int {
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

	var location = 50
	var result = 0
	var prevLocation = 0

	for _, line := range fileLines {
		var direction string = line[:1]
		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}
		prevLocation = location
		if distance > 100 {
			result += (distance / 100)
			distance = mod(distance, 100)
		}
		if direction == "L" {
			location -= distance
			if prevLocation > 0 && location < 0 {
				result += 1
			}
			location = mod(location, 100)
		} else if direction == "R" {
			location += distance
			if prevLocation < 100 && location > 100 {
				result += 1
			}
			location = mod(location, 100)
		} else {
			fmt.Errorf("Unknown direction %s", direction)
		}
		if location == 0 {
			result += 1
		}
	}
	return result
}

func main() {
	fmt.Printf("Day 1 Part 1 [test data] = %d\n", solve_part1("data/day1_test.txt"));
	fmt.Printf("Day 1 Part 2 [test data] = %d\n", solve_part2("data/day1_test.txt"));
	fmt.Printf("Day 1 Part 1 [real data] = %d\n", solve_part1("data/day1.txt"));
	fmt.Printf("Day 1 Part 2 [real data] = %d\n", solve_part2("data/day1.txt"));
}
