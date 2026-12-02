// `go run day02/part2/main.go <input file path>`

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

	fmt.Println(result)
}

var waypoints = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func solve(input string) (int, error) {
	nextWaypoints, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	optimiseOrder(nextWaypoints)

	return calculateDistance(nextWaypoints)
}

func parseInput(input string) ([]rune, error) {
	nextWaypoints := []rune{}

	for _, r := range strings.TrimSpace(input) {
		if !slices.Contains(waypoints, r) {
			return nil, errors.New("invalid direction in input")
		}
		nextWaypoints = append(nextWaypoints, r)
	}

	return nextWaypoints, nil
}

func optimiseOrder(waypoints []rune) {
	desiredOrder := []rune{'r', 'v', 'b', 'g', 'y', 'o'}
	slices.SortFunc(waypoints, func(a, b rune) int {
		return slices.Index(desiredOrder, a) - slices.Index(desiredOrder, b)
	})
}

func calculateDistance(nextWaypoints []rune) (int, error) {
	totalDistance := 0

	currentIdx := 0
	for _, nextWaypoint := range nextWaypoints {
		newIdx := slices.Index(waypoints, nextWaypoint)
		distance := newIdx - currentIdx
		if distance <= 0 {
			distance += len(waypoints)
		}
		totalDistance += distance
		currentIdx = newIdx
	}

	return totalDistance, nil
}
