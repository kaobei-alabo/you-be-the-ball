package ui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Either case names the same physical key; anything but a..z names none.
func TestALetterIsItsKeyInEitherCase(t *testing.T) {
	for _, c := range []struct {
		r    rune
		i    int
		isOK bool
	}{
		{'j', 9, true},
		{'J', 9, true},
		{'a', 0, true},
		{'Z', 25, true},
		{'1', 0, false},
		{'é', 0, false},
		{'Ｊ', 0, false}, // a full-width J is typing, not a key
		{' ', 0, false},
	} {
		i, ok := letterIndex(c.r)
		if ok != c.isOK || ok && i != c.i {
			t.Errorf("letterIndex(%q) = %d, %v; want %d, %v", c.r, i, ok, c.i, c.isOK)
		}
	}
}

// The table is in order, A first and Z last, with no key twice.
func TestTheLetterTableIsAToZ(t *testing.T) {
	if letterKeys[0] != ebiten.KeyA || letterKeys[9] != ebiten.KeyJ || letterKeys[25] != ebiten.KeyZ {
		t.Fatalf("letterKeys A %v, J %v, Z %v", letterKeys[0], letterKeys[9], letterKeys[25])
	}
	seen := map[ebiten.Key]bool{}
	for i, k := range letterKeys {
		if seen[k] {
			t.Errorf("letterKeys[%d] = %v twice", i, k)
		}
		seen[k] = true
	}
}

func TestLetterAndHoldsLetter(t *testing.T) {
	j := PressLetter('J')
	held := Input{}
	held.LettersHeld[16] = true // Q
	for _, c := range []struct {
		name          string
		in            Input
		r             rune
		pressed, hold bool
	}{
		{"pressed J asked as j", j, 'j', true, true},
		{"pressed J asked as J", j, 'J', true, true},
		{"pressed J asked as K", j, 'k', false, false},
		{"pressed J asked as 1", j, '1', false, false},
		{"held Q", held, 'q', false, true},
		{"nothing", Input{}, 'j', false, false},
	} {
		if got := c.in.Letter(c.r); got != c.pressed {
			t.Errorf("%s: Letter = %v, want %v", c.name, got, c.pressed)
		}
		if got := c.in.HoldsLetter(c.r); got != c.hold {
			t.Errorf("%s: HoldsLetter = %v, want %v", c.name, got, c.hold)
		}
	}
}

// A letter is a key like any other: held alone, Any sees it, so the match
// menu's mute lasts until it is let go.
func TestAnySeesALetter(t *testing.T) {
	held := Input{}
	held.LettersHeld[9] = true
	pressed := Input{}
	pressed.Letters[9] = true
	for _, c := range []struct {
		name string
		in   Input
		want bool
	}{
		{"nothing", Input{}, false},
		{"a held letter alone", held, true},
		{"a pressed letter alone", pressed, true},
		{"PressLetter", PressLetter('q'), true},
		{"an action", Press(Cancel), true},
		{"Esc", Input{Esc: true}, true},
		{"typing", Input{Chars: []rune("j")}, true},
	} {
		if got := c.in.Any(); got != c.want {
			t.Errorf("%s: Any = %v, want %v", c.name, got, c.want)
		}
	}
}

// The letters are separate from the six Actions: a pressed W is not Up, and
// Press(Up) holds no letter.
func TestLettersAndActionsAreSeparate(t *testing.T) {
	if in := PressLetter('w'); in.Is(Up) || in.Holds(Up) {
		t.Error("a letter W counted as Up")
	}
	for a := range actionCount {
		in := Press(a)
		for c := 'a'; c <= 'z'; c++ {
			if in.Letter(c) || in.HoldsLetter(c) {
				t.Errorf("Press(%d) holds letter %q", a, c)
			}
		}
	}
}

func TestPressLetterRefusesANonLetter(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("PressLetter('1') did not panic")
		}
	}()
	PressLetter('1')
}
