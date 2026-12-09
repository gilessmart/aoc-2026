package main

import "testing"

func TestParseButtons_EmptyInput(t *testing.T) {
	buttons, err := parseButtons("")

	if err != nil {
		t.Fatal(err)
	}

	if len(buttons) != 0 {
		t.Error("expected empty list of buttons")
	}
}

func TestParseButtons_ValidInput(t *testing.T) {
	buttons, err := parseButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")

	if err != nil {
		t.Fatal(err)
	}

	if want, got := 6, len(buttons); want != got {
		t.Errorf("expected button list length - wanted: %d, got %d\n", want, got)
	}
}

func TestParseButton_UnrecognisedFragment(t *testing.T) {
	_, err := parseButton("[abc]")

	if err == nil {
		t.Fatal("expected an error, got none")
	}

	if err.Error() != "input fragment not recognised" {
		t.Errorf("unexpected error - got: %s\n", err.Error())
	}
}

func TestParseButton_ValidFragments(t *testing.T) {
	testCases := []struct {
		fragment      string
		seedValue     int
		expectedValue int
	}{
		{fragment: "[9]", seedValue: 0, expectedValue: 9},
		{fragment: "[*9]", seedValue: 5, expectedValue: 45},
		{fragment: "[/2]", seedValue: 18, expectedValue: 9},
		{fragment: "[1->9]", seedValue: 212, expectedValue: 292},
		{fragment: "[oct]", seedValue: 36, expectedValue: 44},
		{fragment: "[bksp]", seedValue: 1234, expectedValue: 123},
	}

	for _, tc := range testCases {
		button, err := parseButton(tc.fragment)
		if err != nil {
			t.Errorf("fragment '%s' - parsing failed - %s", tc.fragment, err)
			continue
		}

		if want, got := tc.fragment, button.Description; got != want {
			t.Errorf("fragment '%s' - Button.Description - wanted: %s, got: %s\n", tc.fragment, want, got)
		}

		mw := NewMicrowave()
		mw.Append(tc.seedValue)
		button.Action(mw)

		if want, got := tc.expectedValue, mw.Value; got != want {
			t.Errorf("fragment '%s' - result from Button.Action - wanted: %d, got: %d\n", tc.fragment, want, got)
		}
	}
}
