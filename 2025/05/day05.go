package main

import (
	"aoc/utility"
	"strings"
	"time"

	"fmt"
	"strconv"
)

type Range = utility.Range

func parseInput(path string) ([]Range, []int, error) {
	ranges := []Range{}
	ids := []int{}

	isIngredients := false

	err := utility.ForEachLine(path, false, func(line string, lineNumber int) error {
		if len(line) == 0 {
			isIngredients = true
			return nil
		}

		if isIngredients {
			id, err := strconv.Atoi(line)
			if err != nil {
				return fmt.Errorf("[parseInput][line %d] invalid ingredient id: %s", lineNumber, line)
			}
			ids = append(ids, id)
			return nil
		}

		tokens := strings.Split(line, "-")

		if len(tokens) != 2 {
			return fmt.Errorf("[parseInput][line %d] invalid range: %s", lineNumber, line)
		}

		start, err := strconv.Atoi(tokens[0])

		if err != nil {
			return fmt.Errorf("[parseInput][line %d][min] %s", lineNumber, err.Error())
		}

		end, err := strconv.Atoi(tokens[1])

		if err != nil {
			return fmt.Errorf("[parseInput][line %d][max] %s", lineNumber, err.Error())
		}

		ranges = append(ranges, Range{Start: start, End: end})
		return nil
	})

	if err != nil {
		return nil, nil, err
	}

	return ranges, ids, nil
}

func part1(path string) error {
	ranges, ids, err := parseInput(path)

	if err != nil {
		return err
	}

	result := 0

	for _, id := range ids {
		if utility.IsInAnyRange(id, ranges) {
			result++
		}
	}

	fmt.Println("Result:", result)
	return nil
}

func part2(path string) error {
	ranges, _, err := parseInput(path)

	if err != nil {
		return err
	}

	ranges = utility.MergeRanges(ranges)
	result := 0

	for _, r := range ranges {
		result += r.End - r.Start + 1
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
