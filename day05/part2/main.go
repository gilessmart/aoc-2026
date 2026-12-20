// `go run ./day05/part2 <input file path>`

package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

type CookTimeCombo struct {
	Time        int
	ButtonCombo []*Button
}

func main() {
	if len(os.Args) < 2 {
		panic("no input file path argument supplied")
	}

	filecontent, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	buttons, err := parseButtons(string(filecontent))
	if err != nil {
		panic(err)
	}

	total := 0
	for _, ctc := range getCookTimeCombos(buttons) {
		fmt.Printf("%d - %s\n", ctc.Time, getComboDescription(ctc.ButtonCombo))
		total += ctc.Time
	}
	fmt.Printf("Total: %d\n", total)
}

func getCookTimeCombos(buttons []*Button) []CookTimeCombo {
	cookTimeComboMap := map[int][]*Button{}
	recurseButtons(0, []*Button{}, cookTimeComboMap, buttons)
	return toOrderedList(cookTimeComboMap)
}

func recurseButtons(currentVal int, buttonCombo []*Button, cookTimeComboMap map[int][]*Button, buttons []*Button) {
	// if we've exceeded 4 digits, this branch is complete
	if currentVal > 9999 {
		return
	}

	// if current val is already in the map, this branch is complete
	_, exists := cookTimeComboMap[currentVal]
	if exists {
		return
	}

	// enter the current value into the map
	// cloning because the slice gets appended with each of the buttons in the previously executed for loop,
	// and the backing arrays can be shared - cloning allows us to store a snapshot
	cookTimeComboMap[currentVal] = slices.Clone(buttonCombo)

	// recurse
	for _, button := range buttons {
		nextVal := applyAction(currentVal, button.Action)
		nextButtonCombo := append(buttonCombo, button)
		recurseButtons(nextVal, nextButtonCombo, cookTimeComboMap, buttons)
	}
}

func applyAction(seedVal int, action func(mw *Microwave)) int {
	mw := NewMicrowave()
	mw.Append(seedVal)
	action(mw)
	return mw.Value
}

func toOrderedList(cookTimeComboMap map[int][]*Button) []CookTimeCombo {
	cookTimeComboList := []CookTimeCombo{}
	for t, combo := range cookTimeComboMap {
		cookTimeComboList = append(cookTimeComboList, CookTimeCombo{t, combo})
	}
	slices.SortFunc(cookTimeComboList, func(a, b CookTimeCombo) int {
		return a.Time - b.Time
	})
	return cookTimeComboList
}

func getComboDescription(combo []*Button) string {
	buttonDescriptions := make([]string, len(combo))
	for i, button := range combo {
		buttonDescriptions[i] = button.Description
	}
	return strings.Join(buttonDescriptions, " ")
}
