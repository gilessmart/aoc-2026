package main

import (
	"testing"
)

func TestGetMatchingTransforms(t *testing.T) {
	initialPositions := map[int]*Point{
		1: {0, 0}, 2: {1, 0}, 3: {2, 0},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 2}, 8: {1, 2}, 9: {2, 2},
	}
	gridSize := 3

	testCases := []struct {
		description      string
		targetPositions  map[int]*Point
		wantedTransforms []map[int]*Point
	}{
		{
			description: "no transformations match",
			targetPositions: map[int]*Point{
				1: {0, 0},
				2: {1, 0},
				7: {2, 2},
			},
			wantedTransforms: []map[int]*Point{},
		},
		{
			description: "no re-orientation needed",
			targetPositions: map[int]*Point{
				1: {0, 0},
				2: {1, 0},
				7: {0, 2},
			},
			wantedTransforms: []map[int]*Point{
				{
					1: {0, 0}, 2: {1, 0}, 3: {2, 0},
					4: {0, 1}, 5: {1, 1}, 6: {2, 1},
					7: {0, 2}, 8: {1, 2}, 9: {2, 2},
				},
			},
		},
		{
			description: "clockwise rotation, horizontal reflection",
			targetPositions: map[int]*Point{
				1: {0, 0},
				2: {0, 1},
				7: {2, 0},
			},
			wantedTransforms: []map[int]*Point{
				{
					1: {0, 0}, 2: {0, 1}, 3: {0, 2},
					4: {1, 0}, 5: {1, 1}, 6: {1, 2},
					7: {2, 0}, 8: {2, 1}, 9: {2, 2},
				},
			},
		},
		{
			description: "vertical & horizontal reflection",
			targetPositions: map[int]*Point{
				1: {1, 2},
				2: {0, 2},
				7: {1, 0},
			},
			wantedTransforms: []map[int]*Point{
				{
					1: {1, 2}, 2: {0, 2}, 3: {-1, 2},
					4: {1, 1}, 5: {0, 1}, 6: {-1, 1},
					7: {1, 0}, 8: {0, 0}, 9: {-1, 0},
				},
			},
		},
		{
			description: "multiple transformations match",
			targetPositions: map[int]*Point{
				1: {0, 0},
				2: {1, 0},
			},
			wantedTransforms: []map[int]*Point{
				{
					1: {0, 0}, 2: {1, 0}, 3: {2, 0},
					4: {0, 1}, 5: {1, 1}, 6: {2, 1},
					7: {0, 2}, 8: {1, 2}, 9: {2, 2},
				},
				{
					1: {0, 0}, 2: {1, 0}, 3: {2, 0},
					4: {0, -1}, 5: {1, -1}, 6: {2, -1},
					7: {0, -2}, 8: {1, -2}, 9: {2, -2},
				},
			},
		},
	}

	for _, testCase := range testCases {
		matchingTransforms, err := getMatchingTransforms(initialPositions, gridSize, testCase.targetPositions)
		if err != nil {
			t.Fatal(err)
		}
		err = AssertPositionMapSlices(testCase.description, testCase.wantedTransforms, matchingTransforms)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestGetTranslationOffset(t *testing.T) {
	positions := map[int]*Point{
		1: {5, 5},
		2: {7, 9},
		3: {4, 8},
	}
	targetPositions := map[int]*Point{
		1: {7, 9},
		2: {9, 12},
	}
	offset := getTranslationOffset(positions, targetPositions)
	if offset != nil {
		t.Error("wanted an offset but got nil")
	}

	positions = map[int]*Point{
		1: {5, 6},
		2: {7, 9},
		3: {4, 8},
	}
	targetPositions = map[int]*Point{
		1: {7, 9},
		2: {9, 12},
	}
	offset = getTranslationOffset(positions, targetPositions)
	if offset == nil {
		t.Fatal("wanted an offset but got nil")
	}
	wantedOffset := Point{2, 3}
	if *offset != wantedOffset {
		t.Errorf("wanted offset %v, got %v", wantedOffset, *offset)
	}
}

func TestReflectH(t *testing.T) {
	positions := map[int]*Point{
		1: {0, 0}, 2: {1, 0}, 3: {2, 0},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 2}, 8: {1, 2}, 9: {2, 2},
	}

	reflectH(positions, 3)

	wanted := map[int]*Point{
		1: {2, 0}, 2: {1, 0}, 3: {0, 0},
		4: {2, 1}, 5: {1, 1}, 6: {0, 1},
		7: {2, 2}, 8: {1, 2}, 9: {0, 2},
	}
	err := AssertPositionMaps(wanted, positions)
	if err != nil {
		t.Fatal(err)
	}
}

func TestReflectV(t *testing.T) {
	positions := map[int]*Point{
		1: {0, 0}, 2: {1, 0}, 3: {2, 0},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 2}, 8: {1, 2}, 9: {2, 2},
	}

	reflectV(positions, 3)

	wanted := map[int]*Point{
		1: {0, 2}, 2: {1, 2}, 3: {2, 2},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 0}, 8: {1, 0}, 9: {2, 0},
	}
	err := AssertPositionMaps(wanted, positions)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRotateC(t *testing.T) {
	positions := map[int]*Point{
		1: {0, 0}, 2: {1, 0}, 3: {2, 0},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 2}, 8: {1, 2}, 9: {2, 2},
	}

	rotateC(positions, 3)

	wanted := map[int]*Point{
		1: {2, 0}, 2: {2, 1}, 3: {2, 2},
		4: {1, 0}, 5: {1, 1}, 6: {1, 2},
		7: {0, 0}, 8: {0, 1}, 9: {0, 2},
	}
	err := AssertPositionMaps(wanted, positions)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRotateAC(t *testing.T) {
	positions := map[int]*Point{
		1: {0, 0}, 2: {1, 0}, 3: {2, 0},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 2}, 8: {1, 2}, 9: {2, 2},
	}

	rotateAC(positions, 3)

	wanted := map[int]*Point{
		1: {0, 2}, 2: {0, 1}, 3: {0, 0},
		4: {1, 2}, 5: {1, 1}, 6: {1, 0},
		7: {2, 2}, 8: {2, 1}, 9: {2, 0},
	}
	err := AssertPositionMaps(wanted, positions)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTranslateBy(t *testing.T) {
	positions := map[int]*Point{
		1: {0, 0}, 2: {1, 0}, 3: {2, 0},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 2}, 8: {1, 2}, 9: {2, 2},
	}

	translateBy(positions, &Point{5, 10})

	wanted := map[int]*Point{
		1: {5, 10}, 2: {6, 10}, 3: {7, 10},
		4: {5, 11}, 5: {6, 11}, 6: {7, 11},
		7: {5, 12}, 8: {6, 12}, 9: {7, 12},
	}
	err := AssertPositionMaps(wanted, positions)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCloneNodes(t *testing.T) {
	positions := map[int]*Point{
		1: {0, 0}, 2: {1, 0}, 3: {2, 0},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 2}, 8: {1, 2}, 9: {2, 2},
	}

	newNodes := clonePositions(positions)
	reflectH(newNodes, 3)
	rotateC(newNodes, 3)
	translateBy(newNodes, &Point{2, 3})

	wanted := map[int]*Point{
		1: {0, 0}, 2: {1, 0}, 3: {2, 0},
		4: {0, 1}, 5: {1, 1}, 6: {2, 1},
		7: {0, 2}, 8: {1, 2}, 9: {2, 2},
	}
	err := AssertPositionMaps(wanted, positions)
	if err != nil {
		t.Fatal(err)
	}
}
