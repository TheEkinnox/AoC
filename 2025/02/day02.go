package main

import (
	"aoc/utility"
	"strings"
	"time"

	"fmt"
	"strconv"
)

type Range = utility.Range

func parseInput(path string) ([]Range, error) {
	parsed := []Range{}
	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		ranges := strings.Split(line, ",")
		for i, rangeStr := range ranges {
			if rangeStr == "" {
				continue
			}

			tokens := strings.Split(rangeStr, "-")

			if len(tokens) != 2 {
				return fmt.Errorf("[parseInput][line %d][range %d] invalid range: %s", lineNumber, i, rangeStr)
			}

			start, err := strconv.Atoi(tokens[0])

			if err != nil {
				return fmt.Errorf("[parseInput][line %d][range %d][min] %s", lineNumber, i, err.Error())
			}

			end, err := strconv.Atoi(tokens[1])

			if err != nil {
				return fmt.Errorf("[parseInput][line %d][range %d][max] %s", lineNumber, i, err.Error())
			}

			parsed = append(parsed, Range{Start: start, End: end})
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func part1(path string) error {
	ranges, err := parseInput(path)

	if err != nil {
		return err
	}

	result := 0

	for _, r := range ranges {
		for i := r.Start; i <= r.End; i++ {
			id := strconv.Itoa(i)
			if id[:len(id)/2] == id[len(id)/2:] {
				result += i
			}
		}
	}

	fmt.Println("Result:", result)
	return nil
}

func part2(path string) error {

	ranges, err := parseInput(path)

	if err != nil {
		return err
	}

	isValid := func(id string) bool {
		for i := len(id) / 2; i > 0; i-- {
			if (len(id)%i) == 0 && strings.Count(id, id[:i]) == len(id)/i {
				return false
			}
		}

		return true
	}

	result := 0
	for _, r := range ranges {
		for i := r.Start; i <= r.End; i++ {
			if !isValid(strconv.Itoa(i)) {
				result += i
			}
		}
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
