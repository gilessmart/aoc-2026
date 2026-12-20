// `go run ./day06/part2 <input file path>`

package main

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
)

func main() {
	inputText, err := readInput()
	if err != nil {
		panic(err)
	}

	nodeNeighborsMap, targetPositionsMap, targetNodeID, err := parseInput(inputText)
	if err != nil {
		panic(err)
	}

	nodesMap, gridSize, err := generateNodesMap(nodeNeighborsMap)
	if err != nil {
		panic(err)
	}

	positionsMap := extractPositions(nodesMap)

	transformedPositionsMap, err := getMatchingTransform(positionsMap, gridSize, targetPositionsMap)
	if err != nil {
		panic(err)
	}

	position, ok := transformedPositionsMap[targetNodeID]
	if ok {
		fmt.Printf("%d,%d\n", position.X, position.Y)
	} else {
		fmt.Printf("target node %d not found\n", targetNodeID)
	}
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

func generateNodesMap(neighborsMap map[int][]int) (map[int]*LightNode, int, error) {
	nodesMap := map[int]*LightNode{}

	// create initial node map & link neighbors together
	for id, neighborIDs := range neighborsMap {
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

	gridSize, err := intRoot(len(nodesMap))
	if err != nil {
		return nil, 0, err
	}

	err = populateNodePositions(nodesMap, gridSize)
	if err != nil {
		return nil, 0, err
	}

	return nodesMap, gridSize, err
}

func intRoot(square int) (int, error) {
	root := int(math.Round(math.Sqrt(float64(square)))) // rounding in case we get x.9999999... or similar
	if root*root != square {
		return 0, fmt.Errorf("%d is not a square number", square)
	}
	return root, nil
}

func populateNodePositions(nodesMap map[int]*LightNode, gridSize int) error {
	grid := make([][]*LightNode, gridSize)
	for i := range gridSize {
		grid[i] = make([]*LightNode, gridSize)
	}

	var node *LightNode

	// top left corner piece - any corner
	nodesList := toOrderedList(nodesMap)
	node = findNode(nodesList, func(n *LightNode) bool {
		return len(n.Neighbors) == 2
	})
	if node == nil {
		return errors.New("no suitable node found")
	}
	node.PlaceOnGrid(grid, 0, 0)

	// rest of first row
	for i := 1; i < gridSize; i++ {
		node := findNode(grid[0][i-1].Neighbors, func(n *LightNode) bool {
			return !n.IsOnGrid() && len(n.Neighbors) < 4
		})
		if node == nil {
			return errors.New("no suitable node found")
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
				return errors.New("no suitable node found")
			}
			node.PlaceOnGrid(grid, row, col)
		}
	}

	return nil
}

func toOrderedList(nodesMap map[int]*LightNode) []*LightNode {
	list := slices.Collect(maps.Values(nodesMap))
	slices.SortFunc(list, func(a, b *LightNode) int {
		return a.ID - b.ID
	})
	return list
}

func findNode(nodes []*LightNode, match func(*LightNode) bool) *LightNode {
	for _, node := range nodes {
		if match(node) {
			return node
		}
	}
	return nil
}

func extractPositions(nodesMap map[int]*LightNode) map[int]*Point {
	positionsMap := map[int]*Point{}
	for id, node := range nodesMap {
		positionsMap[id] = node.Position
	}
	return positionsMap
}

func getMatchingTransform(positionsMap map[int]*Point, gridSize int, targetPositionsMap map[int]*Point) (map[int]*Point, error) {
	transformedPositionsMaps, err := getMatchingTransforms(positionsMap, gridSize, targetPositionsMap)
	if err != nil {
		return nil, err
	}
	if len(transformedPositionsMaps) != 1 {
		return nil, fmt.Errorf("wanted 1 transform that matched the target positions but got %d", len(transformedPositionsMaps))
	}
	return transformedPositionsMaps[0], nil
}
