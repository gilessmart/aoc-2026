package main

import (
	"slices"
)

type LightNode struct {
	ID        int
	Neighbors []*LightNode
	Position  *Point
}

func (node *LightNode) SetNeighbor(neighbor *LightNode) {
	if !slices.Contains(node.Neighbors, neighbor) {
		node.Neighbors = append(node.Neighbors, neighbor)
	}
}

func (node *LightNode) PlaceOnGrid(grid [][]*LightNode, row, col int) {
	grid[row][col] = node
	node.Position = &Point{X: col, Y: row}
}

func (node *LightNode) IsOnGrid() bool {
	return node.Position != nil
}

type Point struct {
	X, Y int
}
