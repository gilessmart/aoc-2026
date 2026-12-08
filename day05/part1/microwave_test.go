package main

import "testing"

func TestAppend(t *testing.T) {
	mw := NewMicrowave()

	mw.Append(3)
	if want, got := 3, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}

	mw.Append(3)
	if want, got := 33, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}
}

func TestMultiply(t *testing.T) {
	mw := NewMicrowave()

	mw.Multiply(11)
	if want, got := 0, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}

	mw.Append(123)
	mw.Multiply(11)
	if want, got := 1353, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}
}

func TestDivide(t *testing.T) {
	mw := NewMicrowave()

	mw.Append(118)
	mw.Divide(7)
	if want, got := 16, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}

	mw.Divide(7)
	if want, got := 2, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}
}

func TestReplace(t *testing.T) {
	mw := NewMicrowave()
	mw.Append(1021)
	mw.Replace(1, 8)
	if want, got := 8028, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}

	mw = NewMicrowave()
	mw.Replace(0, 8)
	if want, got := 8, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}
}

func TestOctal(t *testing.T) {
	mw := NewMicrowave()

	mw.Append(123)

	mw.Octal()
	if want, got := 173, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}

	mw.Octal()
	if want, got := 255, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}
}

func TestBackspace(t *testing.T) {
	mw := NewMicrowave()
	mw.Append(26)

	mw.Backspace()
	if want, got := 2, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}

	mw.Backspace()
	if want, got := 0, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}

	mw.Backspace()
	if want, got := 0, mw.Value; want != got {
		t.Errorf("wanted: %d, got: %d", want, got)
	}
}
