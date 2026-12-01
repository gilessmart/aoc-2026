// `go run day01/part1/main.go <input file path>`

package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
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

func solve(input string) (int, error) {
	ids, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	frequencies := toFrequencyMap(ids)
	top3, err := getTop3(frequencies)
	if err != nil {
		return 0, err
	}

	return top3[0] * top3[1] * top3[2], nil
}

func parseInput(input string) ([]int, error) {
	lines := strings.Fields(input)

	ids := make([]int, len(lines))
	for i, line := range lines {
		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}

	return ids, nil
}

func toFrequencyMap(ids []int) map[int]int {
	result := map[int]int{}
	for _, id := range ids {
		result[id] = result[id] + 1
	}
	return result
}

func getTop3(frequencies map[int]int) ([3]int, error) {
	type IDCount struct {
		id   int
		freq int
	}

	if len(frequencies) < 3 {
		return [3]int{}, errors.New("less than 3 items in frequency map")
	}

	idCounts := []IDCount{}
	for id, freq := range frequencies {
		idCounts = append(idCounts, IDCount{id, freq})
	}

	sort.Slice(idCounts, func(i, j int) bool {
		return idCounts[i].freq > idCounts[j].freq
	})

	return [3]int{idCounts[0].id, idCounts[1].id, idCounts[2].id}, nil
}
