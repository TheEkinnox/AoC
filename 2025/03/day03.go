package main

import (
	"aoc/utility"
	"math"
	"time"

	"fmt"
	"strconv"
)

func parseInput(path string) ([][]int, error) {
	parsed := [][]int{}
	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		bank := []int{}

		for i, c := range line {
			val, err := strconv.Atoi(string(c))

			if err != nil {
				return fmt.Errorf("[parseInput][line %d][rune %d] %s", lineNumber, i, err.Error())
			}

			bank = append(bank, val)
		}

		parsed = append(parsed, bank)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func part1(path string) error {
	banks, err := parseInput(path)

	if err != nil {
		return err
	}

	result := 0

	for _, bank := range banks {
		highest := 0
		for i := range bank {
			for j := i + 1; j < len(bank); j++ {
				val := bank[i]*10 + bank[j]
				if val > highest {
					highest = val
				}
			}
		}

		result += highest
	}

	fmt.Println("Result:", result)
	return nil
}

func getMaxJoltageImpl(bank []int, maxDepth int, start int, depth int) (int, error) {
	if depth > maxDepth {
		return 0, fmt.Errorf("max depth exceeded")
	}

	if start >= len(bank) {
		return 0, fmt.Errorf("start index out of range")
	}

	end := len(bank) - (maxDepth - depth)
	max, maxI := utility.SliceMax(bank[:end], start)

	if depth == maxDepth {
		return max, nil
	}

	nextMax, err := getMaxJoltageImpl(bank, maxDepth, maxI+1, depth+1)

	if err != nil {
		return 0, err
	}

	val := bank[maxI]*int(math.Pow(10, float64(maxDepth-depth))) + nextMax
	return val, nil
}

func getMaxJoltage(bank []int, digits int) (int, error) {
	return getMaxJoltageImpl(bank, digits-1, 0, 0)
}

func part2(path string) error {
	banks, err := parseInput(path)

	if err != nil {
		return err
	}

	result := 0

	for _, bank := range banks {
		highest, err := getMaxJoltage(bank, 12)

		if err != nil {
			return err
		}

		result += highest
	}

	fmt.Println("Result:", result)
	return nil
}

func main() {
	fmt.Print("[Part 1] ")
	start := time.Now()
	err := part1("input.txt")
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("[error][part 1]%s\n", err.Error())
	}

	fmt.Println("Execution time:", elapsed)

	fmt.Print("\n[Part 2] ")
	start = time.Now()
	err = part2("input.txt")
	elapsed = time.Since(start)

	if err != nil {
		fmt.Printf("[error][part 2]%s\n", err.Error())
	}

	fmt.Println("Execution time:", elapsed)
}
