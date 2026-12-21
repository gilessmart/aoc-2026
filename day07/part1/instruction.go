package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Vector2 struct {
	X, Y int
}

type Instruction interface {
	GetPosition(map[string]Instruction) (*Vector2, error)
}

func parseInstructions(input string) (map[string]Instruction, error) {
	instructions := map[string]Instruction{}

	for line := range strings.Lines(input) {
		trimmedLine := strings.TrimSpace(line)

		if label, instruction, ok := parseAtInstruction(trimmedLine); ok {
			instructions[label] = instruction
			continue
		}

		if label, instruction, ok := parseFromInstruction(trimmedLine); ok {
			instructions[label] = instruction
			continue
		}

		if label, instruction, ok := parseBetweenInstruction(trimmedLine); ok {
			instructions[label] = instruction
			continue
		}

		return nil, fmt.Errorf("failed to parse instruction '%s'", line)
	}

	return instructions, nil
}

type AtInstruction struct {
	position *Vector2
}

func (ai *AtInstruction) GetPosition(map[string]Instruction) (*Vector2, error) {
	return ai.position, nil
}

func parseAtInstruction(line string) (string, *AtInstruction, bool) {
	pattern := regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
	matches := pattern.FindStringSubmatch(line)
	if matches == nil {
		return "", nil, false
	}

	x, err := strconv.Atoi(matches[2])
	if err != nil {
		return "", nil, false
	}

	y, err := strconv.Atoi(matches[3])
	if err != nil {
		return "", nil, false
	}

	instruction := &AtInstruction{
		position: &Vector2{x, y},
	}

	return matches[1], instruction, true
}

type FromInstruction struct {
	offset    *Vector2
	fromLabel string
}

func (ins *FromInstruction) GetPosition(instructions map[string]Instruction) (*Vector2, error) {
	fromInstruction, ok := instructions[ins.fromLabel]
	if !ok {
		return nil, fmt.Errorf("can't find instruction with label '%s'", ins.fromLabel)
	}

	fromPosition, err := fromInstruction.GetPosition(instructions)
	if err != nil {
		return nil, err
	}

	position := Vector2{
		fromPosition.X + ins.offset.X,
		fromPosition.Y + ins.offset.Y,
	}

	return &position, nil
}

func parseFromInstruction(line string) (string, *FromInstruction, bool) {
	pattern := regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	matches := pattern.FindStringSubmatch(line)
	if matches == nil {
		return "", nil, false
	}

	x, err := strconv.Atoi(matches[2])
	if err != nil {
		return "", nil, false
	}

	y, err := strconv.Atoi(matches[3])
	if err != nil {
		return "", nil, false
	}

	instruction := &FromInstruction{
		offset:    &Vector2{x, y},
		fromLabel: matches[4],
	}

	return matches[1], instruction, true
}

type BetweenInstruction struct {
	betweenLabels [2]string
}

func (ins *BetweenInstruction) GetPosition(instructions map[string]Instruction) (*Vector2, error) {
	fromInstruction, ok := instructions[ins.betweenLabels[0]]
	if !ok {
		return nil, fmt.Errorf("can't find instruction with label '%s'", ins.betweenLabels[0])
	}

	fromPosition, err := fromInstruction.GetPosition(instructions)
	if err != nil {
		return nil, err
	}

	toInstruction, ok := instructions[ins.betweenLabels[1]]
	if !ok {
		return nil, fmt.Errorf("can't find instruction with label '%s'", ins.betweenLabels[1])
	}

	toPosition, err := toInstruction.GetPosition(instructions)
	if err != nil {
		return nil, err
	}

	position := Vector2{
		(fromPosition.X + toPosition.X) / 2,
		(fromPosition.Y + toPosition.Y) / 2,
	}

	return &position, nil
}

func parseBetweenInstruction(line string) (string, *BetweenInstruction, bool) {
	pattern := regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
	matches := pattern.FindStringSubmatch(line)
	if matches == nil {
		return "", nil, false
	}

	instruction := &BetweenInstruction{
		betweenLabels: [2]string{matches[2], matches[3]},
	}

	return matches[1], instruction, true
}
