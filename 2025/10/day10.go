package main

import (
	"aoc/utility"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"fmt"

	"github.com/draffensperger/golp" // This requires prebuilt LPSolve binaries - see instructions in package readme
)

type Button = []int
type Machine struct {
	indicatorLights   []bool
	lightRequirements []bool

	joltage             []int
	joltageRequirements []int

	buttons       []Button
	isJoltageMode bool
}

func (machine Machine) pressButton(idx int) {
	for _, i := range machine.buttons[idx] {
		if machine.isJoltageMode {
			machine.joltage[i]++
		} else {
			machine.indicatorLights[i] = !machine.indicatorLights[i]
		}
	}
}

func (machine Machine) isValidSequence(sequence []int) bool {
	utility.Fill(machine.indicatorLights, false)
	utility.Fill(machine.joltage, 0)

	for _, btnIdx := range sequence {
		machine.pressButton(btnIdx)
	}

	if machine.isJoltageMode {
		return utility.CompareSlices(machine.joltage, machine.joltageRequirements)
	}
	return utility.CompareSlices(machine.indicatorLights, machine.lightRequirements)
}

func recursiveForEach_Impl(count, depth, maxDepth int, fn func(depth, i int) bool) bool {
	for i := range count {
		var result bool
		if depth == maxDepth {
			result = fn(depth, i)
		} else {
			result = fn(depth, i) || recursiveForEach_Impl(count, depth+1, maxDepth, fn)
		}

		if result {
			return true
		}
	}

	return false
}

func RecursiveForEach(count, maxDepth int, fn func(depth, i int) bool) bool {
	return recursiveForEach_Impl(count, 0, maxDepth-1, fn)
}

func (machine Machine) getShortestSequence() []int {
	btnCount := len(machine.buttons)
	startSeqLen := 1
	maxSeqLen := btnCount * 3

	if machine.isJoltageMode {
		startSeqLen = slices.Max(machine.joltageRequirements)
		maxSeqLen = math.MaxInt
	}

	for seqLen := startSeqLen; seqLen <= maxSeqLen; seqLen++ {
		sequence := make([]int, seqLen)
		found := RecursiveForEach(btnCount, seqLen, func(depth, i int) bool {
			sequence[depth] = i
			return depth == seqLen-1 && machine.isValidSequence(sequence)
		})

		if found {
			return sequence
		}
	}

	return nil
}

func (machine Machine) getShortestJoltageSequence() ([]float64, error) {
	btnCount := len(machine.buttons)
	joltageCount := len(machine.joltage)
	constraints := make([][]float64, joltageCount)

	for i := range joltageCount {
		constraints[i] = make([]float64, btnCount)
	}

	for i := range btnCount {
		for _, idx := range machine.buttons[i] {
			constraints[idx][i] = 1
		}
	}

	lp := golp.NewLP(0, btnCount)

	for i, joltage := range machine.joltageRequirements {
		lp.AddConstraint(constraints[i], golp.EQ, float64(joltage))
	}

	obj := make([]float64, btnCount)

	for i := range btnCount {
		lp.SetInt(i, true)
		obj[i] = 1
	}

	lp.SetObjFn(obj)
	result := lp.Solve()

	if result != golp.OPTIMAL {
		return nil, fmt.Errorf("no solution found for joltage requirements %v", machine.joltageRequirements)
	}

	sequence := lp.Variables()

	// DEBUG
	// utility.Fill(machine.joltage, 0)

	// for i := range joltageCount {
	// 	for j, presses := range sequence {
	// 		machine.joltage[i] += int(constraints[i][j] * presses)
	// 	}
	// }

	// if !utility.CompareSlices(machine.joltage, machine.joltageRequirements) {
	// 	return nil, fmt.Errorf("solver produced invalid sequence %v\nfinal joltage: %v\nexpected: %v", sequence, machine.joltage, machine.joltageRequirements)
	// }

	return sequence, nil
}

func parseInput(path string) ([]Machine, error) {
	sectionsRegex := regexp.MustCompile(`\[([\.#]+)\] ((?:\([\d,]+\) )+)\{([\d,]+)\}`)

	parsed := []Machine{}
	err := utility.ForEachLine(path, true, func(line string, lineNumber int) error {
		sections := sectionsRegex.FindStringSubmatch(line)

		if len(sections) != 4 {
			return fmt.Errorf("[parseInput][line %d] Invalid section count (%d/3)\n%v", lineNumber, len(sections), sections)
		}

		var machine Machine
		machine.indicatorLights = make([]bool, len(sections[1]))
		machine.lightRequirements = make([]bool, len(sections[1]))
		for i, r := range sections[1] {
			machine.lightRequirements[i] = r == '#'
		}

		buttons := strings.Split(strings.TrimSpace(sections[2]), " ")
		machine.buttons = make([]Button, len(buttons))
		for i, btn := range buttons {
			var err error
			machine.buttons[i], err = utility.ReadInts(btn[1:len(btn)-1], ",") // ignore parenthesis

			if err != nil {
				return fmt.Errorf("[parseInput][line %d][button %d] %s", lineNumber, i, err.Error())
			}
		}

		var err error
		machine.joltageRequirements, err = utility.ReadInts(sections[3], ",")

		if err != nil {
			return fmt.Errorf("[parseInput][line %d][sections] %s", lineNumber, err.Error())
		}

		machine.joltage = make([]int, len(machine.joltageRequirements))

		parsed = append(parsed, machine)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return parsed, nil
}

func part1(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	result := 0

	for i, machine := range parsed {
		sequence := machine.getShortestSequence()

		if sequence == nil {
			return fmt.Errorf("[error][machine %d] No valid sequence found", i)
		}

		result += len(sequence)
	}

	fmt.Println("Result:", result)
	return nil
}

func part2(path string) error {
	parsed, err := parseInput(path)

	if err != nil {
		return err
	}

	result := 0

	for i, machine := range parsed {
		machine.isJoltageMode = true
		sequence, err := machine.getShortestJoltageSequence()

		if err != nil {
			return fmt.Errorf("[error][machine %d] %s", i, err.Error())
		}

		seqLen := int(utility.Sum(sequence))
		// fmt.Printf("[machine %d/%d] Sequence length: %d\n", i+1, len(parsed), seqLen) // PRINT
		result += seqLen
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
