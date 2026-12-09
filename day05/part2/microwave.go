package main

import (
	"slices"
)

type Microwave struct {
	Value int
}

func NewMicrowave() *Microwave {
	return &Microwave{}
}

func (mw *Microwave) Append(val int) {
	digits := toDigits(val, 10)
	for _, digit := range digits {
		mw.Value *= 10
		mw.Value += digit
	}
}

func (mw *Microwave) Multiply(val int) {
	mw.Value *= val
}

func (mw *Microwave) Divide(val int) {
	mw.Value /= val
}

func (mw *Microwave) Replace(from, to int) {
	if mw.Value == 0 && from == 0 {
		mw.Value = to
	} else {
		digits := toDigits(mw.Value, 10)
		for i, digit := range digits {
			if digit == from {
				digits[i] = to
			}
		}
		mw.Value = fromDigits(digits)
	}
}

func (mw *Microwave) Octal() {
	digits := toDigits(mw.Value, 8)
	mw.Value = fromDigits(digits)
}

func (mw *Microwave) Backspace() {
	digits := toDigits(mw.Value, 10)
	if len(digits) < 2 {
		mw.Value = 0
	} else {
		digits = digits[:len(digits)-1]
		mw.Value = fromDigits(digits)
	}
}

func toDigits(val, base int) []int {
	digits := []int{}
	for ; val > 0; val /= base {
		digits = slices.Insert(digits, 0, val%base)
	}
	return digits
}

func fromDigits(digits []int) int {
	result := 0
	for _, digit := range digits {
		result *= 10
		result += digit
	}
	return result
}
