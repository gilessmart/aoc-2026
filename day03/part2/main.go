// `go run day03/part2/main.go <input file path>`

package main

import (
	"errors"
	"fmt"
	"os"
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
	treemap, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	squareCount := countSquares(treemap)

	return squareCount, nil
}

func parseInput(input string) ([][]bool, error) {
	lines := strings.Fields(input)

	if len(lines) == 0 {
		return nil, errors.New("input is empty")
	}

	treemap := make([][]bool, len(lines))
	for lineIdx, line := range lines {
		if len(line) != len(lines[0]) {
			return nil, errors.New("line lengths uneven")
		}
		treemap[lineIdx] = make([]bool, len(line))
		for colIdx, r := range line {
			if r == '#' {
				treemap[lineIdx][colIdx] = true
			}
		}
	}

	return treemap, nil
}

func countSquares(treemap [][]bool) int {
	rowCount := len(treemap)
	colCount := len(treemap[0])

	squareCount := 0

	// check grid-aligned squares..
	// for every line except the last one
	for rowIdx := range rowCount - 1 {
		// for every position in the line except the last one
		for colIdx := range colCount - 1 {
			// if there's no tree at the current position, skip out
			if !treemap[rowIdx][colIdx] {
				continue
			}
			// otherwise, check all possible grid-aligned squares for which the current position
			// is the top left corner
			largestSquare := min(rowCount-rowIdx, colCount-colIdx)
			for squareSize := 2; squareSize <= largestSquare; squareSize++ {
				top := rowIdx
				bottom := rowIdx + squareSize - 1
				left := colIdx
				right := colIdx + squareSize - 1
				if treemap[top][right] && treemap[bottom][right] && treemap[bottom][left] {
					squareCount++
				}
			}
		}
	}

	// check off-axis squares..
	// for every line except the last 2
	for rowIdx := range rowCount - 2 {
		// for every position in the line except the last 2
		for colIdx := range colCount - 2 {
			largestSquare := min(rowCount-rowIdx, colCount-colIdx)
			// for all squares that fit in the grid from this start point
			for squareSize := 3; squareSize <= largestSquare; squareSize++ {
				top := rowIdx
				bottom := rowIdx + squareSize - 1
				left := colIdx
				right := colIdx + squareSize - 1
				// offset top left rightward, top right downward, bottom right leftward, bottom left upward
				// and check if all 4 are trees
				for offset := 1; offset < squareSize-1; offset++ {
					if treemap[top][left+offset] && treemap[top+offset][right] && treemap[bottom][right-offset] && treemap[bottom-offset][colIdx] {
						squareCount++
					}
				}
			}
		}
	}

	return squareCount
}
