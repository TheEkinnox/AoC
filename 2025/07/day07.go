package main

import (
	"aoc/utility"
	"time"

	"fmt"
)

type Grid = utility.Grid[rune]

type Manifold struct {
	grid  Grid
	start int
}

func parseInput(path string) (Manifold, error) {
	parsed := Manifold{}
	grid, err := utility.ReadGrid(path, utility.StringToRuneSlice)

	if err != nil {
		return Manifold{}, fmt.Errorf("[parseInput]%s", err.Error())
	}

	parsed.grid = grid

	for i, r := range parsed.grid.Data[0] {
		if r == 'S' {
			parsed.start = i
			break
		}
	}

	return parsed, nil
}

func countSplits(grid Grid, x int, y int, visited []bool) int {
	for curY := y; curY < grid.Lines; curY++ {
		visitedIdx := grid.Get1DIndex(utility.Vec2{x, curY})

		if visited[visitedIdx] {
			return 0
		}

		visited[visitedIdx] = true

		if grid.Data[curY][x] == '^' {
			result := 1 + countSplits(grid, x-1, curY, visited) + countSplits(grid, x+1, curY, visited)

			return result
		}
	}

	return 0
}

func part1(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	visited := make([]bool, parsed.grid.Cols*parsed.grid.Lines)
	fmt.Println("Result:", countSplits(parsed.grid, parsed.start, 1, visited))
	return nil
}

func countTimelines(grid Grid, x int, y int, visited []int) int {
	for curY := y; curY < grid.Lines; curY++ {
		visitedIdx := grid.Get1DIndex(utility.Vec2{x, curY})

		if visited[visitedIdx] >= 0 {
			return visited[visitedIdx]
		}

		if grid.Data[curY][x] == '^' {
			result := countTimelines(grid, x-1, curY, visited) + countTimelines(grid, x+1, curY, visited)
			visited[visitedIdx] = result
			return result
		}
	}

	return 1
}

func part2(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	visited := make([]int, parsed.grid.Cols*parsed.grid.Lines)
	utility.Fill(visited, -1)

	result := countTimelines(parsed.grid, parsed.start, 1, visited)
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
