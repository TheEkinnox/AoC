package main

import (
	"aoc/utility"
	"slices"
	"time"

	"fmt"
)

type Vec2 = utility.Vec2
type Rect struct {
	min Vec2
	max Vec2
}

func (rect Rect) area() int {
	return (utility.Abs(rect.max[0]-rect.min[0]) + 1) * (utility.Abs(rect.max[1]-rect.min[1]) + 1)
}

func parseInput(path string) ([]Vec2, error) {
	parsed := []Vec2{}

	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		var tmp Vec2
		count, err := fmt.Sscanf(line, "%d,%d\n", &tmp[0], &tmp[1])

		if count != 2 {
			return fmt.Errorf("[parseInput][line %d] invalid token count (%d/2)", lineNumber, count)
		}

		if err != nil {
			return fmt.Errorf("[parseInput][line %d] %s", lineNumber, err.Error())
		}

		parsed = append(parsed, tmp)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func (rect Rect) String() string {
	return fmt.Sprintf("{ min: %v, max: %v, area: %v }", rect.min, rect.max, rect.area())
}

func printRects(rects []Rect) {
	fmt.Println("Rects: [")

	for i, rect := range rects {
		fmt.Printf("  [%d]: %v\n", i, rect)
	}

	fmt.Println("]")
}

func getRects(tiles []Vec2, decompressionMap [][]int) []Rect {
	rects := make([]Rect, 0, len(tiles)*(len(tiles)-1)/2)

	for i := range tiles {
		tile := tiles[i]

		for j := i + 1; j < len(tiles); j++ {
			if j == i {
				continue
			}

			rects = append(rects, Rect{tile, tiles[j]})
		}
	}

	slices.SortFunc(rects, func(a, b Rect) int {
		if decompressionMap != nil {
			aA := (utility.Abs(a.max[0]-a.min[0]) + 1) * (utility.Abs(a.max[1]-a.min[1]) + 1)
			bA := (utility.Abs(b.max[0]-b.min[0]) + 1) * (utility.Abs(b.max[1]-b.min[1]) + 1)
			err := utility.DecompressVecs(decompressionMap, &a.min, &a.max, &b.min, &b.max)

			if err != nil {
				panic(err)
			}

			if aA == a.area() {
				panic("aA != a.area()")
			}

			if bA == b.area() {
				panic("bA != b.area()")
			}
		}

		return b.area() - a.area()
	})

	// printRects(rects) // PRINT
	return rects
}

func part1(path string) error {
	tiles, err := parseInput(path)

	if err != nil {
		return err
	}

	fmt.Println("Result:", getRects(tiles, nil)[0].area())
	return nil
}

type Grid = utility.Grid[rune]

func isBoundary(val *rune) bool {
	return *val == '#' || *val == 'X'
}

func drawRect(grid Grid, from, to Vec2, r rune) {
	grid.DrawRectFunc(from, to, r, isBoundary)
}

func buildGrid(tiles []Vec2) Grid {
	lines := slices.MaxFunc(tiles, func(a, b Vec2) int {
		return a[1] - b[1]
	})[1] + 1

	cols := slices.MaxFunc(tiles, func(a, b Vec2) int {
		return a[0] - b[0]
	})[0] + 1

	grid := utility.MakeGrid(lines, cols, ' ')

	for i, tile := range tiles {
		*grid.At(tile) = '#'

		if i > 0 {
			drawRect(grid, tiles[i-1], tile, 'X')
		}

		if i < len(tiles)-1 {
			drawRect(grid, tile, tiles[i+1], 'X')
		} else {
			drawRect(grid, tile, tiles[0], 'X')
		}
	}

	// Fill the whole outline to handle edge cases the shape touches the borders (i.e. with compressed coordinates)
	// fmt.Printf("\nPre-flood:\n%v\n", grid) // PRINT
	for x := range grid.Cols {
		grid.FloodFill(Vec2{x, 0}, '.', isBoundary)
		grid.FloodFill(Vec2{x, grid.Lines - 1}, '.', isBoundary)
	}

	for y := range grid.Lines {
		grid.FloodFill(Vec2{0, y}, '.', isBoundary)
		grid.FloodFill(Vec2{grid.Cols - 1, y}, '.', isBoundary)
	}

	// fmt.Printf("\nPre-fill:\n%v\n", grid) // PRINT
	grid.DrawRectFunc(Vec2{0, 0}, Vec2{grid.Cols - 1, grid.Lines - 1}, 'X', func(val *rune) bool {
		return *val != ' '
	})

	return grid
}

func isValid(rect *Rect, grid Grid) bool {
	startCol := utility.Min(rect.min[0], rect.max[0])
	startLine := utility.Min(rect.min[1], rect.max[1])

	endCol := utility.Max(rect.min[0], rect.max[0])
	endLine := utility.Max(rect.min[1], rect.max[1])

	for line := startLine; line <= endLine; line++ {
		for col := startCol; col <= endCol; col++ {
			r := grid.Data[line][col]
			if r != 'X' && r != '#' {
				return false
			}
		}
	}

	return true
}

func part2(path string) error {
	tiles, err := parseInput(path)

	if err != nil {
		return err
	}

	// BEGIN TMP
	{
		uncompressed := slices.Clone(tiles)
		compressionMap := utility.CompressVecs(tiles)
		// fmt.Printf("\nUncompressed: %v\nCompressed: %v\nCompression map: %v\n", uncompressed, tiles, compressionMap) // PRINT

		err := utility.DecompressVecSlice(tiles, compressionMap)

		if err != nil {
			return err
		}

		// fmt.Printf("Decompressed: %v\n", tiles) // PRINT
		if !utility.CompareSlices(uncompressed, tiles) {
			return fmt.Errorf("decompressed coordinates don't match original value")
		}
	}
	// END TMP

	decompressionMap := utility.CompressVecs(tiles)
	rects := getRects(tiles, decompressionMap)
	grid := buildGrid(tiles)

	// fmt.Print("Grid:\n", grid, "\n") // PRINT

	for i, rect := range rects {
		if !isValid(&rect, grid) {
			continue
		}

		// BEGIN PRINT
		// grid.DrawRectFunc(rect.min, rect.max, '?', func(val *rune) bool {
		// 	return false
		// })

		// fmt.Printf("Grid:\n%v\n", grid)
		// fmt.Printf("Compresed rect[%d]: %v\n", i, rect)
		// END PRINT

		err := utility.DecompressVecs(decompressionMap, &rect.min, &rect.max)

		if err != nil {
			return err
		}

		// fmt.Printf("rect[%d]: %v\n", i, rect) // PRINT
		utility.MaybeUnused(i)

		fmt.Println("Result:", rect.area())
		return nil
	}

	return fmt.Errorf("no valid rectangle found")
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
