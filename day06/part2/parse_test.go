package main

import (
	"testing"
)

func TestSplitInput(t *testing.T) {
	inputText := `1-2,3
4-2,3
----
1-1,1
4-0,0
----
3`

	nodeNeighborsText, targetPositionsText, targetIDText, err := splitInput(inputText)

	if err != nil {
		t.Fatal(err)
	}

	if want, got := "1-2,3\n4-2,3", nodeNeighborsText; got != want {
		t.Errorf("wanted '%s', got '%s'", want, got)
	}

	if want, got := "1-1,1\n4-0,0", targetPositionsText; got != want {
		t.Errorf("wanted '%s', got '%s'", want, got)
	}

	if want, got := "3", targetIDText; got != want {
		t.Errorf("wanted '%s', got '%s'", want, got)
	}
}

func TestParseNodeNeighbors(t *testing.T) {
	input := "1-2\n3-1\n4-2,3"

	nodeNeighborsMap, err := parseNodeNeighbors(input)
	if err != nil {
		t.Fatalf(`unexpected error - %v`, err)
	}

	wantedNodeNeighbors := map[int][]int{
		1: []int{2},
		3: []int{1},
		4: []int{2, 3},
	}
	err = AssertNeighborMaps(wantedNodeNeighbors, nodeNeighborsMap)
	if err != nil {
		t.Error(err)
	}
}

func TestParseTargetPositions(t *testing.T) {
	input := "1-2,3\n4-5,6"

	targetPositions, err := parseTargetPositions(input)
	if err != nil {
		t.Fatalf(`unexpected error - %v`, err)
	}

	wantedPositions := map[int]*Point{
		1: {2, 3},
		4: {5, 6},
	}
	err = AssertPositionMaps(wantedPositions, targetPositions)
	if err != nil {
		t.Error(err)
	}
}

func TestParseTargetID(t *testing.T) {
	input := "123"

	targetID, err := parseTargetID(input)
	if err != nil {
		t.Fatalf(`unexpected error - %v`, err)
	}

	if want, got := 123, targetID; want != got {
		t.Errorf("wanted %d, got %d", want, got)
	}
}
