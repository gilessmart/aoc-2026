package main

import (
	"fmt"
	"testing"
)

func TestParseInputLine_1LinkedID(t *testing.T) {
	id, linkedIds, err := parseInputLine("7-8")
	if err != nil {
		t.Fatal(err)
	}

	if want, got := 7, id; want != got {
		t.Fatalf("wanted: %d, got: %d", want, got)
	}

	err = AssertIntSlice([]int{8}, linkedIds)
	if err != nil {
		t.Error(err)
	}
}

func TestParseInputLine_2LinkedIDs(t *testing.T) {
	id, linkedIds, err := parseInputLine("13-23,34")
	if err != nil {
		t.Fatal(err)
	}

	if want, got := 13, id; want != got {
		t.Fatalf("wanted: %d, got: %d", want, got)
	}

	err = AssertIntSlice([]int{23, 34}, linkedIds)
	if err != nil {
		t.Error(err)
	}
}

func TestParseInputLine_3LinkedIDs(t *testing.T) {
	id, linkedIds, err := parseInputLine("5-7,6,2")
	if err != nil {
		t.Fatal(err)
	}

	if want, got := 5, id; want != got {
		t.Fatalf("wanted: %d, got: %d", want, got)
	}

	err = AssertIntSlice([]int{7, 6, 2}, linkedIds)
	if err != nil {
		t.Error(err)
	}
}

func AssertIntSlice(want, got []int) error {
	if w, g := len(want), len(got); w != g {
		return fmt.Errorf("slices were different lengths - wanted: %d, got %d", w, g)
	}

	for i := range len(want) {
		if w, g := want[i], got[i]; w != g {
			return fmt.Errorf("slices differed at position %d - wanted: %d, got %d", i, w, g)
		}
	}

	return nil
}
