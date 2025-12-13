package main

import (
	"aoc/utility"
	"slices"
	"strings"
	"time"

	"fmt"
	"strconv"
)

type Operation struct {
	values []int
	op     rune
}

func part1(path string) error {
	var parsed []Operation
	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		tokens := utility.DeleteEmpty(strings.Split(line, " "))

		if len(parsed) == 0 {
			parsed = make([]Operation, len(tokens))
		}

		for i, token := range tokens {
			op := &parsed[i]

			if token == "+" || token == "*" {
				op.op = rune(token[0])
				continue
			}

			val, err := strconv.Atoi(token)

			if err != nil {
				return fmt.Errorf("[parseInput][line %d] %s", lineNumber, err.Error())
			}

			op.values = append(op.values, val)
		}
		return nil
	})

	if err != nil {
		return err
	}

	result := 0

	for _, operation := range parsed {
		res := operation.values[0]
		for i := 1; i < len(operation.values); i++ {
			switch operation.op {
			case '+':
				res += operation.values[i]
			case '*':
				res *= operation.values[i]
			}
		}
		result += res
	}

	fmt.Println("Result:", result)
	return nil
}

func findStart(start int, lineNumber int, lines []string) int {
	isValid := true

	for {
		if start == 0 {
			return start
		}

		for i, line := range lines {
			if i == lineNumber {
				continue
			}

			if line[start-1] != ' ' {
				isValid = false
				start--
				break
			}
		}

		if isValid {
			return start
		}

		isValid = true
	}
}

func part2(path string) error {
	var parsed []Operation
	lines := []string{}
	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		lines = append(lines, line)
		return nil
	})

	if err != nil {
		return err
	}

	var starts []int
	for lineNumber, line := range lines {
		var tokens []string

		if len(parsed) == 0 {
			tokens = utility.DeleteEmpty(strings.Split(line, " "))
			parsed = make([]Operation, len(tokens))
			starts = make([]int, len(tokens))

			offset := 0
			for i, token := range tokens {
				startPos := strings.Index(line[offset:], token) + offset
				offset = startPos + len(token)
				starts[i] = findStart(startPos, lineNumber, lines)
			}
		} else {
			tokens = make([]string, len(starts))
		}

		for i, startPos := range starts {
			if i == len(starts)-1 {
				tokens[i] = line[startPos:]
			} else {
				tokens[i] = line[startPos : starts[i+1]-1]
			}
		}

		for i, token := range tokens {
			op := &parsed[i]

			if token[0] == '+' || token[0] == '*' {
				op.op = rune(token[0])
				continue
			}

			numLen := len(token)

			if len(op.values) < numLen {
				op.values = utility.Resize(op.values, numLen)
			}

			for i := 0; i < numLen; i++ {
				if token[numLen-i-1] == ' ' {
					continue
				}

				val, err := strconv.Atoi(token[numLen-i-1 : numLen-i])

				if err != nil {
					return fmt.Errorf("[parseInput][line %d] %s", lineNumber, err.Error())
				}

				op.values[i] *= 10
				op.values[i] += val
			}
		}
	}

	slices.Reverse(parsed)
	result := 0

	for i, operation := range parsed {
		res := operation.values[0]
		for j := 1; j < len(operation.values); j++ {
			switch operation.op {
			case '+':
				res += operation.values[j]
			case '*':
				res *= operation.values[j]
			}
		}

		// fmt.Printf("Op %d: %v | result: %d\n", j, operation, res) // PRINT
		utility.MaybeUnused(i)

		result += res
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
