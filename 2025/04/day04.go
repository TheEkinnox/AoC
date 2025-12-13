package main

import (
	"aoc/utility"
	"time"

	"fmt"
)

func parseInput(path string) ([][]rune, error) {
	parsed := [][]rune{}
	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		parsed = append(parsed, []rune(line))
		return nil
	})

	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func countNeighbors(grid [][]rune, x, y int) int {
	count := 0
	width := len(grid[0])
	height := len(grid)

	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx := x + dx
			ny := y + dy
			if nx >= 0 && nx < width && ny >= 0 && ny < height {
				if grid[ny][nx] == '@' {
					count++
				}
			}
		}
	}

	return count
}

func part1(path string) error {
	grid, err := parseInput(path)

	if err != nil {
		return err
	}

	width := len(grid[0])
	height := len(grid)
	result := 0

	for y := range height {
		for x := range width {
			if grid[y][x] == '@' && countNeighbors(grid, x, y) < 4 {
				result++
			}
		}
	}

	fmt.Println("Result:", result)
	return nil
}

func part2(path string) error {
	grid, err := parseInput(path)

	if err != nil {
		return err
	}

	width := len(grid[0])
	height := len(grid)
	removedCount := 0
	result := 0

	for {
		removedCount = 0
		for y := range height {
			for x := range width {
				if grid[y][x] == '@' && countNeighbors(grid, x, y) < 4 {
					grid[y][x] = '.'
					removedCount++
				}
			}
		}

		if removedCount == 0 {
			break
		}

		result += removedCount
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
