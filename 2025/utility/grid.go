package utility

import (
	"fmt"
)

type Grid[T any] struct {
	Data  [][]T
	Lines int
	Cols  int
}

func MakeGrid[T any](lines, cols int, defaultVal T) (grid Grid[T]) {
	grid.Cols = cols
	grid.Lines = lines
	grid.Data = make([][]T, grid.Lines)

	for i := range grid.Data {
		grid.Data[i] = make([]T, grid.Cols)
		Fill(grid.Data[i], defaultVal)
	}

	return
}

func GetIndexFrom2DPos(x, y int, width int) int {
	if x < 0 || x >= width {
		return -1
	}

	return y*width + x
}

func (grid Grid[T]) Get1DIndex(pos Vec2) int {
	return GetIndexFrom2DPos(pos[0], pos[1], grid.Cols)
}

func (grid Grid[T]) At(pos Vec2) *T {
	return &grid.Data[pos[1]][pos[0]]
}

func (grid Grid[T]) FormattedString(itemFmt string) string {
	var out string

	for line := range grid.Lines {
		for col := range grid.Cols {
			out += fmt.Sprintf(itemFmt, grid.Data[line][col])
		}
		out += "\n"
	}

	return out
}

func (grid Grid[T]) String() string {
	switch any(grid.Data[0][0]).(type) {
	case rune:
		return grid.FormattedString("%c")
	default:
		return grid.FormattedString("%v")
	}
}

func (grid Grid[T]) Print(itemFmt string) {
	fmt.Print(grid.FormattedString(itemFmt))
}

func (grid Grid[T]) DrawRectFunc(from, to Vec2, val T, shouldSkip func(val *T) bool) {
	startCol := Min(from[0], to[0])
	startLine := Min(from[1], to[1])

	endCol := Max(from[0], to[0])
	endLine := Max(from[1], to[1])

	for line := startLine; line <= endLine; line++ {
		for col := startCol; col <= endCol; col++ {
			if shouldSkip(&grid.Data[line][col]) {
				continue
			}

			grid.Data[line][col] = val
		}
	}
}

func (grid Grid[T]) FloodFill(start Vec2, val T, shouldSkip func(val *T) bool) {
	if shouldSkip(grid.At(start)) {
		return
	}

	visited := make([]bool, grid.Lines*grid.Cols)
	var toVisit Queue[Vec2]
	toVisit.Push(start)

	for {
		pos := toVisit.Pop()

		*grid.At(pos) = val
		visited[grid.Get1DIndex(pos)] = true

		neighbors := []Vec2{{pos[0] - 1, pos[1]}, {pos[0] + 1, pos[1]}, {pos[0], pos[1] - 1}, {pos[0], pos[1] + 1}}

		for _, neighbor := range neighbors {
			idx := grid.Get1DIndex(neighbor)
			if idx < 0 || idx >= len(visited) || visited[idx] || shouldSkip(grid.At(neighbor)) {
				continue
			}

			visited[idx] = true
			toVisit.Push(neighbor)
		}

		if toVisit.IsEmpty() {
			break
		}
	}
}

func StringToRuneSlice(s string) ([]rune, error) {
	return []rune(s), nil
}

func ReadGrid[T any](path string, fn func(string) ([]T, error)) (Grid[T], error) {
	grid := Grid[T]{}

	err := ForEachLine(path, true, func(line string, lineNumber int) error {
		if grid.Cols == 0 {
			grid.Cols = len(line)
		} else if grid.Cols != len(line) {
			return fmt.Errorf("[line %d] Invalid width (%d/%d)", lineNumber, len(line), grid.Cols)
		}

		data, err := fn(line)

		if err != nil {
			return err
		}

		if data != nil {
			grid.Data = append(grid.Data, data)
		}

		return nil
	})

	if err != nil {
		return Grid[T]{}, err
	}

	grid.Lines = len(grid.Data)

	return grid, nil
}
