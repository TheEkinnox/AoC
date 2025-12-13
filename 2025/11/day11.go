package main

import (
	"aoc/utility"
	"strings"
	"time"

	"fmt"
)

type Links []string
type Path []string

func parseInput(path string) (map[string]Links, error) {
	parsed := map[string]Links{}
	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		parsed[line[:3]] = strings.Split(line[5:], " ")
		return nil
	})

	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func countPaths_Impl(links map[string]Links, from, to string, visited map[string]int, dac, fft bool) int {
	key := fmt.Sprint(from, dac, fft)
	val, ok := visited[key]

	if ok {
		return val
	}

	if from == to {
		result := utility.Ternary(dac && fft, 1, 0)
		visited[key] = result
		return result
	}

	count := 0

	for _, link := range links[from] {
		count += countPaths_Impl(links, link, to, visited, dac || from == "dac", fft || from == "fft")
	}

	visited[key] = count
	return count
}

func countPaths(links map[string]Links, from, to string) int {
	visited := make(map[string]int)
	return countPaths_Impl(links, from, to, visited, true, true)
}

func part1(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	fmt.Println("Result:", countPaths(parsed, "you", "out"))
	return nil
}

func countValidPaths(links map[string]Links, from, to string) int {
	visited := make(map[string]int)
	return countPaths_Impl(links, from, to, visited, from == "dac", from == "fft")
}

func part2(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	fmt.Println("Result:", countValidPaths(parsed, "svr", "out"))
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
