package main

import (
	"aoc/utility"
	"cmp"
	"slices"
	"strings"
	"time"

	"fmt"
	"strconv"
)

type Point struct {
	pos       utility.Vec3
	distances []int
}

type Link = [2]int
type Circuit = []int

func (point Point) String() string {
	return fmt.Sprintf("{\n  pos:   %v\n  dists: %v\n}", point.pos, point.distances)
}

func parseInput(path string) ([]Point, error) {
	parsed := make([]Point, 0, 1000)
	tmp := [3]int{}

	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		tokens := strings.Split(line, ",")

		if len(tokens) != 3 {
			return fmt.Errorf("[parseInput][line %d] invalid token count (%d/%d)", lineNumber, len(tokens), len(tmp))
		}

		for i, token := range tokens {
			val, err := strconv.Atoi(token)

			if err != nil {
				return fmt.Errorf("[parseInput][line %d] %s", lineNumber, err.Error())
			}

			tmp[i] = val
		}

		parsed = append(parsed, Point{utility.Vec3{tmp[0], tmp[1], tmp[2]}, nil})
		return nil
	})

	if err != nil {
		return nil, err
	}

	count := len(parsed)

	for i := range parsed {
		point := &parsed[i]
		point.distances = make([]int, count)

		for j, other := range parsed {
			if j == i {
				point.distances[j] = 0
				continue
			}

			point.distances[j] = utility.SqrDistance(point.pos, other.pos)
		}
	}

	return parsed, nil
}

func printPoints(points []Point) {
	for i, point := range points {
		fmt.Printf("[%d] = %v\n", i, point)
	}
}

func makeLinks(points []Point, maxCount int) []Link {
	pointCount := len(points)
	links := make([]Link, 0, pointCount*(pointCount-1)/2)

	for i := range points {
		for j := i + 1; j < len(points); j++ {
			links = append(links, Link{i, j})
		}
	}

	slices.SortFunc(links, func(a, b Link) int {
		aDist := points[a[0]].distances[a[1]]
		bDist := points[b[0]].distances[b[1]]
		return cmp.Compare(aDist, bDist)
	})

	if maxCount > 0 && len(links) > maxCount {
		links = links[:maxCount]
	}

	// fmt.Printf("Links: %v\n", links) // PRINT
	return links
}

func makeCircuits(links []Link, pointCount int) ([]Circuit, Link) {
	var glueLink Link
	circuits := make([]Circuit, pointCount/2)
	pointToCircuit := make([]int, pointCount)
	utility.Fill(pointToCircuit, -1)

	for _, link := range links {
		c0 := pointToCircuit[link[0]]
		c1 := pointToCircuit[link[1]]

		if c0 != -1 && c1 != -1 {
			if c0 == c1 {
				continue
			}

			c0Ptr := &circuits[c0]
			c1Ptr := &circuits[c1]

			*c0Ptr = append(*c0Ptr, *c1Ptr...)
			for _, p := range *c1Ptr {
				pointToCircuit[p] = c0
			}

			*c1Ptr = nil
		} else if c0 == -1 && c1 == -1 {
			idx := len(circuits)
			circuits = append(circuits, link[:])
			pointToCircuit[link[0]] = idx
			pointToCircuit[link[1]] = idx
		} else if c0 != -1 {
			pointToCircuit[link[1]] = c0
			circuits[c0] = append(circuits[c0], link[1])
		} else if c1 != -1 {
			pointToCircuit[link[0]] = c1
			circuits[c1] = append(circuits[c1], link[0])
		} else {
			panic("unreachable")
		}

		glueLink = link
	}

	slices.SortFunc(circuits, func(a, b Circuit) int {
		return len(b) - len(a)
	})

	firstNilIdx := slices.IndexFunc(circuits, func(c Circuit) bool {
		return c == nil
	})

	if firstNilIdx == -1 {
		firstNilIdx = len(circuits)
	}

	return circuits[:firstNilIdx], glueLink
}

func printCircuits(circuits []Circuit, maxCount int) {
	if maxCount == -1 {
		maxCount = len(circuits)
	}

	fmt.Printf("%d Circuits - Top %d:\n", len(circuits), maxCount)

	for _, c := range circuits[:utility.Min(maxCount, len(circuits))] {
		fmt.Printf("- %v (%d element(s))\n", c, len(c))
	}
}

func part1(path string, maxCount int) error {
	points, err := parseInput(path)

	if err != nil {
		return err
	}

	// printPoints(points) // PRINT

	if maxCount > len(points) {
		maxCount = len(points)
	}

	links := makeLinks(points, maxCount)
	circuits, _ := makeCircuits(links, len(points))

	// printCircuits(circuits, -1) // PRINT

	result := 1

	for _, circuit := range circuits[:utility.Min(3, len(circuits))] {
		result *= len(circuit)
	}

	fmt.Println("Result:", result)
	return nil
}

func part2(path string) error {
	points, err := parseInput(path)

	if err != nil {
		return err
	}

	// printPoints(points) // PRINT

	links := makeLinks(points, -1)
	_, glueLink := makeCircuits(links, len(points))
	result := points[glueLink[0]].pos[0] * points[glueLink[1]].pos[0]

	fmt.Println("Result:", result)
	return nil
}

func main() {
	fmt.Print("[Part 1] ")
	start := time.Now()
	err := part1("input.txt", 1000)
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
