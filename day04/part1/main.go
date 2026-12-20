// `go run ./day04/part1 <input file path>`

package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		panic("no input file path argument supplied")
	}

	file, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	result, err := solve(string(file))
	if err != nil {
		panic(err)
	}

	fmt.Printf("Total: %v\n", result)
}

func solve(input string) (int, error) {
	patterns, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	total := 0

	for _, pattern := range patterns {
		matches := generateMatches(pattern)
		trimRepetition(matches)
		shortestMatchLen := shortestLen(matches)
		total += shortestMatchLen
		fmt.Printf("%s: %v\n", pattern, shortestMatchLen)
	}

	return total, nil
}

func parseInput(input string) ([]string, error) {
	validRunes := []rune{'r', 'o', 'y', 'g', 'b', 'v', '?'}

	lines := strings.Fields(input)
	if len(lines) == 0 {
		return nil, errors.New("input is empty")
	}

	for _, line := range lines {
		for _, r := range line {
			if !slices.Contains(validRunes, r) {
				return nil, errors.New("invalid character in input")
			}

		}
	}

	return lines, nil
}

func generateMatches(pattern string) []string {
	colors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	wildcardCount := strings.Count(pattern, "?")
	combinationCount := int(math.Pow(float64(len(colors)), float64(wildcardCount)))

	matches := make([]string, combinationCount)
	for i := range combinationCount {
		match := strings.Clone(pattern)
		j := i
		for range wildcardCount {
			color := colors[j%6]
			match = strings.Replace(match, "?", string(color), 1)
			j = j / 6
		}
		matches[i] = match
	}

	return matches
}

func trimRepetition(matches []string) {
	for matchIdx, match := range matches {
		for i := 1; i < len(match); i++ {
			left := match[:i]
			right := match[i:]
			if repeats(left, right) {
				matches[matchIdx] = left
				break
			}
		}
	}
}

func repeats(left, right string) bool {
	for i := range len(right) {
		if left[i%len(left)] != right[i] {
			return false
		}
	}
	return true
}

func shortestLen(matches []string) int {
	shortest := len(matches[0])
	for _, match := range matches[1:] {
		if len(match) < shortest {
			shortest = len(match)
		}
	}
	return shortest
}
