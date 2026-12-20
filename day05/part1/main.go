// `go run ./day05/part1 <input file path>`

package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

type CookTimeCombos struct {
	Time         int
	ButtonCombos [][]*Button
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
		description := getComboDescription(ctc.ButtonCombos[0])
		fmt.Printf("%d - %s\n", ctc.Time, description)
		total += ctc.Time
	}
	fmt.Printf("Total: %d\n", total)
}

func getCookTimeCombos(buttons []*Button) []CookTimeCombos {
	buttonCombos := getButtonCombinations(buttons)

	cookTimeCombosMap := map[int][][]*Button{}
	for _, combo := range buttonCombos {
		cookTime := getCookTime(combo)
		cookTimeCombosMap[cookTime] = append(cookTimeCombosMap[cookTime], combo)
	}

	cookTimeCombosList := []CookTimeCombos{}
	for t, combo := range cookTimeCombosMap {
		cookTimeCombosList = append(cookTimeCombosList, CookTimeCombos{t, combo})
	}
	slices.SortFunc(cookTimeCombosList, func(a, b CookTimeCombos) int {
		return a.Time - b.Time
	})

	return cookTimeCombosList
}

func getComboDescription(combo []*Button) string {
	buttonDescriptions := make([]string, len(combo))
	for i, button := range combo {
		buttonDescriptions[i] = button.Description
	}
	return strings.Join(buttonDescriptions, ", ")
}

func getButtonCombinations(buttons []*Button) [][]*Button {
	result := [][]*Button{}
	// add no-button entry
	result = append(result, []*Button{})
	// add single-button entries
	for _, action := range buttons {
		result = append(result, []*Button{action})
	}
	// add 2-button entries
	result = slices.Concat(result, getButtonCombinationsOfLen(buttons, 2))
	// add 3 button entries
	result = slices.Concat(result, getButtonCombinationsOfLen(buttons, 3))
	return result
}

func getButtonCombinationsOfLen(buttons []*Button, comboLen int) [][]*Button {
	buttonCount := len(buttons)
	comboCount := int(math.Pow(float64(buttonCount), float64(comboLen)))

	result := make([][]*Button, comboCount)
	for i := range comboCount {
		i2 := i
		for range comboLen {
			result[i] = slices.Insert(result[i], 0, buttons[i2%buttonCount])
			i2 /= buttonCount
		}
	}
	return result
}

func getCookTime(combo []*Button) int {
	mw := NewMicrowave()
	for _, button := range combo {
		button.Action(mw)
	}
	return mw.Value
}
