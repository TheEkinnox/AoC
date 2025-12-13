package main

import (
	"aoc/utility"
	"time"

	"fmt"
	"strconv"
)

func parseInput(path string) ([]int, error) {
	fmt.Printf("TODO: Process input from \"%s\"\n", path)

	parsed := []int{}
	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		val, err := strconv.Atoi(line)

		if err != nil {
			return fmt.Errorf("[parseInput][line %d] %s", lineNumber, err.Error())
		}

		parsed = append(parsed, val)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func part1(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	result := utility.Sum(parsed)
	fmt.Println("Result:", result)
	return nil
}

func part2(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	result := utility.Sum(parsed)
	fmt.Println("Result:", result)
	return nil
}

func main() {
	fmt.Print("[Part 1] ")
	start := time.Now()
	err := part1("ex.txt")
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("[error][part 1]%s\n", err.Error())
	}

	fmt.Println("Execution time:", elapsed)

	fmt.Print("\n[Part 2] ")
	start = time.Now()
	err = part2("ex2.txt")
	elapsed = time.Since(start)

	if err != nil {
		fmt.Printf("[error][part 2]%s\n", err.Error())
	}

	fmt.Println("Execution time:", elapsed)
}
