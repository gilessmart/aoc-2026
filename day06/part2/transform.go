package main

import (
	"errors"
	"fmt"
)

var orientationTransformations = [][]func(map[int]*Point, int){
	{},
	{rotateC},
	{rotateAC},
	{reflectH},
	{reflectV},
	{reflectV, reflectH},
	{rotateAC, reflectV},
	{rotateC, reflectV},
}

func getMatchingTransforms(positions map[int]*Point, gridSize int, targetPositions map[int]*Point) ([]map[int]*Point, error) {
	if len(targetPositions) == 0 {
		return nil, errors.New("target positions map is empty")
	}

	for id := range targetPositions {
		if _, ok := positions[id]; !ok {
			return nil, fmt.Errorf("no position for id %d in positions map", id)
		}
	}

	transformedPositions := []map[int]*Point{}

	for _, transformations := range orientationTransformations {
		candidatePositions := clonePositions(positions)

		applyTransformations(transformations, candidatePositions, gridSize)

		if offset := getTranslationOffset(candidatePositions, targetPositions); offset != nil {
			translateBy(candidatePositions, offset)
			transformedPositions = append(transformedPositions, candidatePositions)
		}
	}

	return transformedPositions, nil
}

func clonePositions(positions map[int]*Point) map[int]*Point {
	result := map[int]*Point{}
	for id, point := range positions {
		result[id] = &Point{point.X, point.Y}
	}
	return result
}

func applyTransformations(transformCombo []func(map[int]*Point, int), candidatePositions map[int]*Point, gridSize int) {
	for _, transform := range transformCombo {
		transform(candidatePositions, gridSize)
	}
}

func getTranslationOffset(candidatePositions map[int]*Point, targetPositions map[int]*Point) *Point {
	offsets := []*Point{}

	for id, targetPosition := range targetPositions {
		offset := calculateOffset(candidatePositions[id], targetPosition)
		offsets = append(offsets, offset)
	}

	for _, offset := range offsets[1:] {
		if *offset != *offsets[0] {
			return nil
		}
	}

	return offsets[0]
}

func calculateOffset(origin, destination *Point) *Point {
	return &Point{
		X: destination.X - origin.X,
		Y: destination.Y - origin.Y,
	}
}

func reflectH(positions map[int]*Point, size int) {
	for _, position := range positions {
		position.X = size - 1 - position.X
	}
}

func reflectV(positions map[int]*Point, size int) {
	for _, position := range positions {
		position.Y = size - 1 - position.Y
	}
}

func rotateC(positions map[int]*Point, size int) {
	for _, position := range positions {
		x := size - 1 - position.Y
		y := position.X
		position.X = x
		position.Y = y
	}
}

func rotateAC(positions map[int]*Point, size int) {
	for _, position := range positions {
		x := position.Y
		y := size - 1 - position.X
		position.X = x
		position.Y = y
	}
}

func translateBy(positions map[int]*Point, offset *Point) {
	for _, position := range positions {
		position.X += offset.X
		position.Y += offset.Y
	}
}
