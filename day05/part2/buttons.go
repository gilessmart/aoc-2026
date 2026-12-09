package main

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

type Button struct {
	Description string
	Action      func(mw *Microwave)
}

func parseButtons(input string) ([]*Button, error) {
	buttons := []*Button{}

	for _, fragment := range strings.Fields(input) {
		button, err := parseButton(fragment)
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, button)
	}

	return buttons, nil
}

func parseButton(fragment string) (*Button, error) {
	for reg, actionFactory := range buttonFactories {
		matches := reg.FindStringSubmatch(fragment)
		if len(matches) == 0 {
			continue
		}

		action, err := actionFactory(matches[1:])
		if err != nil {
			return nil, err
		}

		button := &Button{
			Description: matches[0],
			Action:      action,
		}
		return button, nil
	}

	return nil, errors.New("input fragment not recognised")
}

var buttonFactories = map[*regexp.Regexp]func(submatches []string) (func(mw *Microwave), error){
	regexp.MustCompile(`\[(\d+)\]`):        createAppendAction,
	regexp.MustCompile(`\[\*(\d+)\]`):      createMultiplyAction,
	regexp.MustCompile(`\[/(\d+)\]`):       createDivideAction,
	regexp.MustCompile(`\[(\d+)->(\d+)\]`): createReplaceAction,
	regexp.MustCompile(`\[oct\]`):          createOctalAction,
	regexp.MustCompile(`\[bksp\]`):         createBackspaceAction,
}

func createAppendAction(submatches []string) (func(mw *Microwave), error) {
	operand, err := strconv.Atoi(submatches[0])
	if err != nil {
		return nil, errors.New("error parsing input fragment")
	}
	return func(mw *Microwave) { mw.Append(operand) }, nil
}

func createMultiplyAction(submatches []string) (func(mw *Microwave), error) {
	operand, err := strconv.Atoi(submatches[0])
	if err != nil {
		return nil, errors.New("error parsing input fragment")
	}
	return func(mw *Microwave) { mw.Multiply(operand) }, nil
}

func createDivideAction(submatches []string) (func(mw *Microwave), error) {
	operand, err := strconv.Atoi(submatches[0])
	if err != nil {
		return nil, errors.New("error parsing input fragment")
	}
	return func(mw *Microwave) { mw.Divide(operand) }, nil
}

func createReplaceAction(submatches []string) (func(mw *Microwave), error) {
	from, err := strconv.Atoi(submatches[0])
	if err != nil {
		return nil, errors.New("error parsing input fragment")
	}
	to, err := strconv.Atoi(submatches[1])
	if err != nil {
		return nil, errors.New("error parsing input fragment")
	}
	return func(mw *Microwave) { mw.Replace(from, to) }, nil
}

func createOctalAction(submatches []string) (func(mw *Microwave), error) {
	return func(mw *Microwave) { mw.Octal() }, nil
}

func createBackspaceAction(submatches []string) (func(mw *Microwave), error) {
	return func(mw *Microwave) { mw.Backspace() }, nil
}
