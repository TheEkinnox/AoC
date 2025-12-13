package main

import (
	"aoc/utility"
	"slices"
	"strings"
	"time"

	"fmt"
)

type Shape = utility.Grid[rune]
type Region struct {
	width  int
	height int
	counts []int
}

type Input struct {
	shapes  []Shape
	regions []Region
}

func parseRegion(line string) (Region, error) {
	var region Region

	count, err := fmt.Sscanf(line, "%dx%d:", &region.width, &region.height)

	if err != nil {
		return Region{}, fmt.Errorf("[parseRegion][Sscanf] %s", err.Error())
	}

	if count != 2 {
		return Region{}, fmt.Errorf("[parseRegion][Sscanf] invalid item count (%d/2)", count)
	}

	region.counts, err = utility.ReadInts(line[strings.Index(line, " ")+1:], " ")

	if err != nil {
		return Region{}, fmt.Errorf("[parseRegion][ReadInts] %s", err.Error())
	}

	return region, nil
}

func parseInput(path string) (Input, error) {
	var lines []string
	err := utility.ForEachLine(path, false, func(line string, lineNumber int) error {
		lines = append(lines, line)
		return nil
	})

	if err != nil {
		return Input{}, err
	}

	var parsed Input

	lineIdx := len(lines) - 1
	shapeCount := -1
	for ; len(lines[lineIdx]) > 0; lineIdx-- {
		region, err := parseRegion(lines[lineIdx])

		if err != nil {
			return Input{}, fmt.Errorf("[parseInput][line %d]%s", lineIdx+1, err.Error())
		}

		if shapeCount == -1 {
			shapeCount = len(region.counts)
		} else if len(region.counts) != shapeCount {
			return Input{}, fmt.Errorf("[parseInput][line %d] Invalid shape count (%d/%d)", lineIdx+1, len(region.counts), shapeCount)
		}

		parsed.regions = append(parsed.regions, region)
	}

	slices.Reverse(parsed.regions)

	parsed.shapes = make([]Shape, 0, shapeCount)
	var shape Shape

	for i := range lineIdx + 1 {
		line := lines[i]
		if line == fmt.Sprintf("%d:", len(parsed.shapes)) {
			continue
		}

		if len(line) == 0 {
			shape.Lines = len(shape.Data)

			// Heuristic to simplify region validation
			if len(parsed.shapes) > 0 {
				if parsed.shapes[0].Lines != shape.Lines {
					return Input{}, fmt.Errorf("[parseInput][line %d][shape %d] Inconsistent line count (%d/%d)", lineIdx+1, len(parsed.shapes), parsed.shapes[0].Lines, shape.Lines)
				}

				if parsed.shapes[0].Cols != shape.Cols {
					return Input{}, fmt.Errorf("[parseInput][line %d][shape %d] Inconsistent col count (%d/%d)", lineIdx+1, len(parsed.shapes), parsed.shapes[0].Lines, shape.Lines)
				}
			}

			parsed.shapes = append(parsed.shapes, shape)
			shape = Shape{}
			continue
		}

		if shape.Cols == 0 {
			shape.Cols = len(line)
		} else if len(line) != shape.Cols {
			return Input{}, fmt.Errorf("[parseInput][line %d][shape %d] Invalid column count (%d/%d)", lineIdx+1, len(parsed.shapes), len(line), shape.Cols)
		}

		shape.Data = append(shape.Data, []rune(line))
	}

	return parsed, nil
}

func (input Input) String() string {
	var out string

	for i, shape := range input.shapes {
		out += fmt.Sprintf("%d:\n%v\n", i, shape)
	}

	for _, region := range input.regions {
		out += fmt.Sprintf("%dx%d: %v\n", region.width, region.height, region.counts)
	}

	return out
}

var shapeFilledCountCache []int

func (input Input) getShapeFilledCount(idx int) int {
	if shapeFilledCountCache == nil {
		shapeFilledCountCache = make([]int, len(input.shapes))
		utility.Fill(shapeFilledCountCache, -1)
	}

	if shapeFilledCountCache[idx] != -1 {
		return shapeFilledCountCache[idx]
	}

	shape := &input.shapes[idx]
	count := 0

	for line := range shape.Lines {
		for col := range shape.Cols {
			if shape.Data[line][col] == '#' {
				count++
			}
		}
	}

	shapeFilledCountCache[idx] = count
	return count
}

func (input Input) checkRegion(idx int) bool {
	region := input.regions[idx]
	shapeWidth := input.shapes[0].Cols
	shapeHeight := input.shapes[0].Lines

	// If we have enough space to fit completely full shapes it a guaranteed success
	maxCount := (region.width / shapeWidth) * (region.height / shapeHeight)
	totalCount := utility.Sum(region.counts)

	if maxCount >= totalCount {
		return true
	}

	// If we're trying to fill more tiles than we hav available it's a guaranteed fail
	filledTilesCount := 0
	for i, count := range region.counts {
		filledTilesCount += input.getShapeFilledCount(i) * count
	}

	if filledTilesCount > region.width*region.height {
		return false
	}

	// TODO: General case (current solution works with the input but not the example)
	panic("The region couldn't be confirmed valid nor invalid - Implement proper solution to handle this case")
}

func part1(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	// fmt.Println("Parsed:\n", parsed) // PRINT

	result := 0

	for i := range parsed.regions {
		if parsed.checkRegion(i) {
			result++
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
}
