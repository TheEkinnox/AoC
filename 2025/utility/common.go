package utility

import (
	"bufio"
	"os"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/exp/constraints"
)

type Number interface {
	constraints.Integer | constraints.Float
}

type Numeral interface {
	Number | constraints.Complex
}

type ReadLineCallback func(line string, lineNumber int) error

func MaybeUnused[T any](T) {
}

func Count[T comparable](arr []T, val T) int {
	count := 0

	for _, elem := range arr {
		if elem == val {
			count++
		}
	}

	return count
}

func Ternary[T any](condition bool, trueValue T, falseValue T) T {
	if condition {
		return trueValue
	}
	return falseValue
}

func ForEachLine(path string, skipEmpty bool, callback ReadLineCallback) error {

	file, err := os.Open(path)

	if err != nil {
		return err
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := scanner.Text()
		if skipEmpty && len(line) == 0 {
			continue
		}

		if err := callback(line, lineNumber); err != nil {
			return err
		}
	}

	return nil
}

func DeleteEmpty(s []string) []string {
	var r []string
	for _, str := range s {
		if str != "" {
			r = append(r, str)
		}
	}
	return r
}

func Resize[T any](slice []T, size int) []T {
	if len(slice) >= size {
		return slice
	}

	newSlice := make([]T, size)
	copy(newSlice, slice)
	return newSlice
}

func Fill[T any](slice []T, val T) {
	for i := range slice {
		slice[i] = val
	}
}

func MergeSlices[T comparable](s [][]T, removeDuplicates bool) [][]T {
	if len(s) < 2 {
		return s
	}

	out := make([][]T, 0, len(s))

	for _, slice := range s {
		hasMerged := false

		for _, val := range slice {
			for i, outSlice := range out {
				if slices.Index(outSlice, val) != -1 {
					out[i] = append(out[i], slice...)
					hasMerged = true
					break
				}
			}

			if hasMerged {
				break
			}
		}

		if !hasMerged {
			out = append(out, slice)
		}
	}

	if removeDuplicates {
		for i := range out {
			RemoveDuplicates(out[i])
		}
	}

	return out
}

func RemoveDuplicates[T comparable](slice []T) {
	if len(slice) < 2 {
		return
	}

	for i, v := range slice {
		if slices.Index(slice[i+1:], v) != -1 {
			slice = append(slice[:i], slice[i+1:]...)
		}
	}
}

func Flatten[T any](slices [][]T) []T {
	flat := []T{}

	for _, slice := range slices {
		flat = append(flat, slice...)
	}

	return flat
}

func CompareSlices[T comparable](s1, s2 []T) bool {
	if len(s1) != len(s2) {
		return false
	}

	for i, v1 := range s1 {
		if v1 != s2[i] {
			return false
		}
	}

	return true
}

func ReadInts(s, sep string) ([]int, error) {
	tokens := strings.Split(s, sep)
	var out []int
	for _, t := range tokens {
		val, err := strconv.Atoi(t)

		if err != nil {
			return nil, err
		}

		out = append(out, val)
	}

	return out, nil
}

func CloneRefs[T any](s []T) []*T {
	out := make([]*T, len(s))

	for i := range s {
		out[i] = &s[i]
	}

	return out
}
