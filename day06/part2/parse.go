package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func parseInput(inputText string) (map[int][]int, map[int]*Point, int, error) {
	nodeNeighborsText, targetPositionsText, targetIDText, err := splitInput(inputText)
	if err != nil {
		return nil, nil, 0, err
	}

	nodeNeighborsMap, err := parseNodeNeighbors(nodeNeighborsText)
	if err != nil {
		return nil, nil, 0, err
	}

	targetPositionsMap, err := parseTargetPositions(targetPositionsText)
	if err != nil {
		return nil, nil, 0, err
	}

	targetID, err := parseTargetID(targetIDText)
	if err != nil {
		return nil, nil, 0, err
	}

	return nodeNeighborsMap, targetPositionsMap, targetID, nil
}

func splitInput(inputText string) (string, string, string, error) {
	separatorPattern := regexp.MustCompile(`\n-+\n`)
	parts := separatorPattern.Split(inputText, -1)
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("input text needs to have 3 distinct parts, found: %d", len(parts))
	}
	return parts[0], parts[1], parts[2], nil
}

func parseNodeNeighbors(text string) (map[int][]int, error) {
	result := map[int][]int{}

	for line := range strings.FieldsSeq(text) {
		id, neighborIDs, err := parseNodeNeighborsLine(line)
		if err != nil {
			return nil, fmt.Errorf("invalid node neighbor line '%s' - %w", line, err)
		}
		result[id] = neighborIDs
	}

	return result, nil
}

func parseNodeNeighborsLine(line string) (int, []int, error) {
	formatPattern := regexp.MustCompile(`^(\d+)-(\d+)(,(\d+))*$`)
	if !formatPattern.MatchString(line) {
		return 0, nil, errors.New("line does not match expected format")
	}

	digitPattern := regexp.MustCompile(`\d+`)
	matches := digitPattern.FindAllString(line, -1)

	id, err := strconv.Atoi(matches[0])
	if err != nil {
		return 0, nil, fmt.Errorf("ID '%s' could not be converted to int - %w", matches[0], err)
	}

	neighborIDs := []int{}
	for _, match := range matches[1:] {
		neighborID, err := strconv.Atoi(match)
		if err != nil {
			return 0, nil, fmt.Errorf("ID '%s' could not be converted to int - %w", match, err)
		}
		neighborIDs = append(neighborIDs, neighborID)
	}

	return id, neighborIDs, nil
}

func parseTargetPositions(text string) (map[int]*Point, error) {
	result := map[int]*Point{}

	for line := range strings.FieldsSeq(text) {
		id, position, err := parseTargetPositionLine(line)
		if err != nil {
			return nil, fmt.Errorf("invalid target position line '%s' - %w", line, err)
		}
		result[id] = position
	}

	return result, nil
}

func parseTargetPositionLine(line string) (int, *Point, error) {
	pattern := regexp.MustCompile(`^(\d+)-(\d+),(\d+)$`)
	matches := pattern.FindStringSubmatch(line)
	if matches == nil {
		return 0, nil, errors.New("line does not match expected format")
	}

	id, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, nil, fmt.Errorf("ID '%s' could not be converted to int - %w", matches[1], err)
	}

	x, err := strconv.Atoi(matches[2])
	if err != nil {
		return 0, nil, fmt.Errorf("x position '%s' could not be converted to int - %w", matches[2], err)
	}

	y, err := strconv.Atoi(matches[3])
	if err != nil {
		return 0, nil, fmt.Errorf("y position '%s' could not be converted to int - %w", matches[3], err)
	}

	return id, &Point{x, y}, nil
}

func parseTargetID(text string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return 0, fmt.Errorf("invalid target node ID - %w", err)
	}
	return id, nil
}
