package main

import (
	"errors"
	"fmt"
)

func AssertIntSlices(wantedSlice, gotSlice []int) error {
	if want, got := len(wantedSlice), len(gotSlice); want != got {
		return fmt.Errorf("slices were different lengths - wanted: %d, got %d", want, got)
	}

	errs := []error{}

	for i := range len(wantedSlice) {
		if want, got := wantedSlice[i], gotSlice[i]; want != got {
			err := fmt.Errorf("slices differed at position %d - wanted: %d, got %d", i, want, got)
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func AssertNeighborMaps(wantedMap, gotMap map[int][]int) error {
	if want, got := len(wantedMap), len(gotMap); want != got {
		return fmt.Errorf("maps were different lengths - wanted: %d, got %d", want, got)
	}

	for id, wantedNeighborIDs := range wantedMap {
		gotNeighborIDs, ok := gotMap[id]
		if !ok {
			return fmt.Errorf("wanted key %d but it was not found", id)
		}

		err := AssertIntSlices(wantedNeighborIDs, gotNeighborIDs)
		if err != nil {
			return fmt.Errorf("neighbor IDs did not match - %w", err)
		}
	}

	return nil
}

func AssertPositionMaps(wantedPositions, gotPositions map[int]*Point) error {
	if wanted, got := len(wantedPositions), len(gotPositions); wanted != got {
		return fmt.Errorf("position map lengths don't match - wanted: %d, got %d", wanted, got)
	}

	errs := []error{}

	for id, wantedPosition := range wantedPositions {
		gotPosition, ok := gotPositions[id]
		if !ok {
			err := fmt.Errorf("wanted key %d but it was not found", id)
			errs = append(errs, err)
			continue
		}

		if wanted, got := *wantedPosition, *gotPosition; wanted != got {
			err := fmt.Errorf("positions of key %d do not match - wanted %v, got %v", id, wanted, got)
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)

}

func AssertPositionMapSlices(description string, wantedSlice, gotSlice []map[int]*Point) error {
	if len(wantedSlice) != len(gotSlice) {
		return fmt.Errorf("case: %s, wanted %d results, got %d", description, len(wantedSlice), len(gotSlice))
	}

	for i, wantedPositionMap := range wantedSlice {
		gotPositionMap := gotSlice[i]
		err := AssertPositionMaps(wantedPositionMap, gotPositionMap)
		if err != nil {
			return fmt.Errorf("case: %s - position maps at index %d do not match - %w", description, i, err)
		}
	}

	return nil
}
