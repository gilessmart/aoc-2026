// `go run ./day07/part1 <input file path>`

package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	input, err := getInput()
	if err != nil {
		panic(err)
	}

	instructions, err := parseInstructions(input)
	if err != nil {
		panic(err)
	}

	targetLabel := "SHOVEL"
	shovel, ok := instructions[targetLabel]
	if !ok {
		panic(fmt.Sprintf("no location '%s' in input", targetLabel))
	}

	position, err := shovel.GetPosition(instructions)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%d,%d\n", position.X, position.Y)
}

func getInput() (string, error) {
	if len(os.Args) < 2 {
		return "", errors.New("input file path required")
	}

	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		return "", fmt.Errorf("can't read input file - %w", err)
	}

	return string(bytes), nil
}
