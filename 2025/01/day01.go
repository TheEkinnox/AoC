package main

import (
	"aoc/utility"
	"strconv"
	"time"

	"fmt"
)

func part1(path string) error {
	pos := 50
	zeroCount := 0
	err := utility.ForEachLine(path, true, func(line string, _ int) error {
		dir := utility.Ternary(line[0] == 'L', -1, 1)
		count, err := strconv.Atoi(line[1:])

		if err != nil {
			return err
		}

		pos += dir * count
		if pos < 0 {
			pos += 100
		}
		pos %= 100

		if pos == 0 {
			zeroCount++
		}

		return nil
	})

	if err != nil {
		return err
	}

	fmt.Println("Pos: ", pos, " Zero count: ", zeroCount)
	return nil
}

func part2(path string) error {
	pos := 50
	zeroCount := 0

	err := utility.ForEachLine(path, true, func(line string, _ int) error {
		dir := utility.Ternary(line[0] == 'L', -1, 1)
		count, err := strconv.Atoi(line[1:])

		if err != nil {
			return err
		}

		for ; count > 0; count-- {
			pos += dir
			if pos < 0 {
				pos += 100
			} else if pos >= 100 {
				pos -= 100
			}

			if pos == 0 {
				zeroCount++
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	fmt.Println("Pos: ", pos, " Zero count: ", zeroCount)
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
