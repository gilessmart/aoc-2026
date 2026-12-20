// `go run ./day06/part1 <input file path>`

package main

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	inputText, err := readInput()
	if err != nil {
		panic(err)
	}

	idsMap, err := parseInput(inputText)
	if err != nil {
		panic(err)
	}

	nodes := generateNodes(idsMap)

	gridSize, err := intRoot(len(nodes))
	if err != nil {
		panic(err)
	}

	grid, err := createSquareGrid(nodes, gridSize)
	if err != nil {
		panic(err)
	}

	centreNode := grid[gridSize/2][gridSize/2]

	fmt.Println(centreNode.ID)
}

func readInput() (string, error) {
	if len(os.Args) < 2 {
		return "", errors.New("no argument provided")
	}

	text, err := os.ReadFile(os.Args[1])
	if err != nil {
		return "", errors.New("coudn't read file")
	}

	return string(text), nil
}

func parseInput(inputText string) (map[int][]int, error) {
	result := map[int][]int{}

	for _, line := range strings.Fields(inputText) {
		id, neighborIDs, err := parseInputLine(line)
		if err != nil {
			return nil, fmt.Errorf("error parsing input line '%s': %w", line, err)
		}
		result[id] = neighborIDs
	}

	return result, nil
}

func parseInputLine(inputLine string) (int, []int, error) {
	formatPattern := regexp.MustCompile(`^(\d+)-(\d+)(,(\d+))*$`)
	if !formatPattern.MatchString(inputLine) {
		return 0, nil, fmt.Errorf("input line '%s' in unexpected format", inputLine)
	}

	digitPattern := regexp.MustCompile(`\d+`)
	matches := digitPattern.FindAllString(inputLine, -1)

	id, err := strconv.Atoi(matches[0])
	if err != nil {
		return 0, nil, errors.New("error parsing ID")
	}

	neighborIDs := []int{}
	for i, match := range matches[1:] {
		neighborID, err := strconv.Atoi(match)
		if err != nil {
			return 0, nil, fmt.Errorf("error parsing neighbor ID idx %d: '%s'", i, match)
		}
		neighborIDs = append(neighborIDs, neighborID)
	}

	return id, neighborIDs, nil
}

func generateNodes(idsMap map[int][]int) []*LightNode {
	nodesMap := map[int]*LightNode{}

	for id, neighborIDs := range idsMap {
		node, ok := nodesMap[id]
		if !ok {
			node = &LightNode{ID: id}
			nodesMap[id] = node
		}

		for _, neighborID := range neighborIDs {
			neighbor, ok := nodesMap[neighborID]
			if !ok {
				neighbor = &LightNode{ID: neighborID}
				nodesMap[neighborID] = neighbor
			}

			node.SetNeighbor(neighbor)
			neighbor.SetNeighbor(node)
		}
	}

	list := slices.Collect(maps.Values(nodesMap))
	slices.SortFunc(list, func(a, b *LightNode) int {
		return a.ID - b.ID
	})
	return list
}

func createSquareGrid(nodes []*LightNode, gridSize int) ([][]*LightNode, error) {
	grid := make([][]*LightNode, gridSize)
	for i := range gridSize {
		grid[i] = make([]*LightNode, gridSize)
	}

	var node *LightNode

	// top left corner piece - any corner
	node = findNode(nodes, func(n *LightNode) bool {
		return len(n.Neighbors) == 2
	})
	if node == nil {
		return nil, errors.New("no suitable node found")
	}
	node.PlaceOnGrid(grid, 0, 0)

	// rest of first row
	for i := 1; i < gridSize; i++ {
		node := findNode(grid[0][i-1].Neighbors, func(n *LightNode) bool {
			return !n.IsOnGrid() && len(n.Neighbors) < 4
		})
		if node == nil {
			return nil, errors.New("no suitable node found")
		}
		node.PlaceOnGrid(grid, 0, i)
	}

	// remaining rows
	for row := 1; row < gridSize; row++ {
		for col := range gridSize {
			node = findNode(grid[row-1][col].Neighbors, func(n *LightNode) bool {
				return !n.IsOnGrid()
			})
			if node == nil {
				return nil, errors.New("no suitable node found")
			}
			node.PlaceOnGrid(grid, row, col)
		}
	}

	return grid, nil
}

func intRoot(square int) (int, error) {
	root := int(math.Round(math.Sqrt(float64(square)))) // rounding in case we get x.9999999... or similar
	if root*root != square {
		return 0, fmt.Errorf("%d is not a square number", square)
	}
	return root, nil
}

func findNode(nodes []*LightNode, match func(*LightNode) bool) *LightNode {
	for _, node := range nodes {
		if match(node) {
			return node
		}
	}
	return nil
}

type LightNode struct {
	ID        int
	Neighbors []*LightNode
	GridCoord *Point
}

func (node *LightNode) SetNeighbor(neighbor *LightNode) {
	if !slices.Contains(node.Neighbors, neighbor) {
		node.Neighbors = append(node.Neighbors, neighbor)
	}
}

func (node *LightNode) PlaceOnGrid(grid [][]*LightNode, row, col int) {
	grid[row][col] = node
	node.GridCoord = &Point{X: col, Y: row}
}

func (node *LightNode) IsOnGrid() bool {
	return node.GridCoord != nil
}

type Point struct {
	X, Y int
}
