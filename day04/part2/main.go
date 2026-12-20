// `go run ./day04/part2 <input file path>`

package main

import (
	"errors"
	"fmt"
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
	pattern, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	return shortestMatchLen(pattern), nil
}

func parseInput(input string) (string, error) {
	validRunes := []rune{'r', 'o', 'y', 'g', 'b', 'v', '?'}

	lines := strings.Fields(input)
	pattern := strings.Join(lines, "")
	if len(pattern) == 0 {
		return "", errors.New("input is empty")
	}

	for _, r := range pattern {
		if !slices.Contains(validRunes, r) {
			return "", errors.New("invalid character in input")
		}

	}

	return pattern, nil
}

func shortestMatchLen(pattern string) int {
	for i := 1; i < len(pattern); i++ {
		match := pattern[:i]
		if isMatch(pattern, match) {
			return i
		}
	}
	return len(pattern)
}

func isMatch(pattern, candidate string) bool {
	for patternIdx := range len(pattern) {
		candidateIdx := patternIdx % len(candidate)
		if pattern[patternIdx] == candidate[candidateIdx] || pattern[patternIdx] == '?' {
			continue
		}
		if candidate[candidateIdx] == '?' {
			// if the candidate character is ? (and pattern isn't)
			// then update it so if it gets matched against another pattern character, that also matches
			candidate = candidate[:candidateIdx] + string(pattern[patternIdx]) + candidate[candidateIdx+1:]
			continue
		}
		return false
	}
	return true
}
