package ui

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// The keys every game shares [spec Q19]:
//
//   - The app keeps ESC (the match menu, or back), Tab held (who is in the
//     room) and F11 (full screen); a game never sees them.
//   - Actions have the same keys in every game: Up, Down, Left and Right are
//     the arrows and WASD, Confirm is Space or Enter, Cancel is X or
//     Backspace (a game's second action, or undoing a choice).
//   - Every other key is the game's own: letters through Letter/HoldsLetter
//     (W A S D and X are also Actions; read those through the Actions).
//
// Hand-held controllers and keys of one's own choosing come later (v2):
// they change only this file.

// Action is something a player does, whatever key does it.
type Action int

const (
	Up Action = iota
	Down
	Left
	Right
	Confirm
	Cancel
	actionCount
)

var keysOf = [actionCount][]ebiten.Key{
	Up:      {ebiten.KeyArrowUp, ebiten.KeyW},
	Down:    {ebiten.KeyArrowDown, ebiten.KeyS},
	Left:    {ebiten.KeyArrowLeft, ebiten.KeyA},
	Right:   {ebiten.KeyArrowRight, ebiten.KeyD},
	Confirm: {ebiten.KeySpace, ebiten.KeyEnter},
	Cancel:  {ebiten.KeyX, ebiten.KeyBackspace},
}

// letterKeys are the letter keys A..Z in order, by physical key (US
// positions), so that J is the same key whatever the keyboard layout types.
var letterKeys = [26]ebiten.Key{
	ebiten.KeyA, ebiten.KeyB, ebiten.KeyC, ebiten.KeyD, ebiten.KeyE, ebiten.KeyF,
	ebiten.KeyG, ebiten.KeyH, ebiten.KeyI, ebiten.KeyJ, ebiten.KeyK, ebiten.KeyL,
	ebiten.KeyM, ebiten.KeyN, ebiten.KeyO, ebiten.KeyP, ebiten.KeyQ, ebiten.KeyR,
	ebiten.KeyS, ebiten.KeyT, ebiten.KeyU, ebiten.KeyV, ebiten.KeyW, ebiten.KeyX,
	ebiten.KeyY, ebiten.KeyZ,
}

// letterIndex is c's place in letterKeys; either case names the same key,
// and anything but a..z names none.
func letterIndex(c rune) (int, bool) {
	switch {
	case 'a' <= c && c <= 'z':
		return int(c - 'a'), true
	case 'A' <= c && c <= 'Z':
		return int(c - 'A'), true
	}
	return 0, false
}

// pressed is whether a was pressed this frame. Only Read reads the
// keyboard: a game takes the Input it is handed, which leaves out what the
// app's menus used.
func pressed(a Action) bool {
	for _, k := range keysOf[a] {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

// held is whether a is held down now.
func held(a Action) bool {
	for _, k := range keysOf[a] {
		if ebiten.IsKeyPressed(k) {
			return true
		}
	}
	return false
}

// Input is one frame's keys, read once by the app and handed to its
// screens, so that they can be tested without a keyboard.
type Input struct {
	Pressed, Held [actionCount]bool
	// The app's own keys.
	Esc, F11 bool
	Tab      bool // held
	// Typing, for text fields: the characters typed, Backspace pressed or
	// repeating, and paste (⌘V, Ctrl+V).
	Chars     []rune
	Backspace bool
	Paste     bool
	// A game's own keys: the letters pressed this frame and held, A..Z by
	// physical key (US positions), empty while ⌘ or Ctrl is held so that a
	// shortcut is never a move.
	Letters, LettersHeld [26]bool
}

// Is is whether a was pressed this frame.
func (in Input) Is(a Action) bool { return in.Pressed[a] }

// Holds is whether a is held down.
func (in Input) Holds(a Action) bool { return in.Held[a] }

// Letter is whether the letter key c ('j' or 'J') was pressed this frame.
func (in Input) Letter(c rune) bool {
	i, ok := letterIndex(c)
	return ok && in.Letters[i]
}

// HoldsLetter is whether the letter key c is held down.
func (in Input) HoldsLetter(c rune) bool {
	i, ok := letterIndex(c)
	return ok && in.LettersHeld[i]
}

// Any is whether any key at all is pressed or held, typing and letters
// included: a letter held while the menu closes keeps the game's keys
// withheld until it too is let go.
func (in Input) Any() bool {
	for a := range actionCount {
		if in.Pressed[a] || in.Held[a] {
			return true
		}
	}
	for i := range letterKeys {
		if in.Letters[i] || in.LettersHeld[i] {
			return true
		}
	}
	return in.Esc || in.F11 || in.Tab || in.Backspace || in.Paste || len(in.Chars) > 0
}

// Press is an Input with a pressed: for tests.
func Press(a Action) Input {
	var in Input
	in.Pressed[a], in.Held[a] = true, true
	return in
}

// PressLetter is an Input with the letter key c pressed: for tests. It
// panics if c is not a letter, which is a mistake in the test.
func PressLetter(c rune) Input {
	i, ok := letterIndex(c)
	if !ok {
		panic("ui: PressLetter of a non-letter " + string(c))
	}
	var in Input
	in.Letters[i], in.LettersHeld[i] = true, true
	return in
}

// Read reads this frame's keys.
func Read() Input {
	var in Input
	for a := range actionCount {
		in.Pressed[a], in.Held[a] = pressed(a), held(a)
	}
	for i, k := range letterKeys {
		in.Letters[i], in.LettersHeld[i] = inpututil.IsKeyJustPressed(k), ebiten.IsKeyPressed(k)
	}
	in.Esc = inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	in.F11 = inpututil.IsKeyJustPressed(ebiten.KeyF11)
	in.Tab = ebiten.IsKeyPressed(ebiten.KeyTab)
	in.Chars = ebiten.AppendInputChars(nil)
	in.Backspace = repeating(ebiten.KeyBackspace)
	mod := ebiten.IsKeyPressed(ebiten.KeyMeta) || ebiten.IsKeyPressed(ebiten.KeyControl)
	in.Paste = mod && inpututil.IsKeyJustPressed(ebiten.KeyV)
	if mod {
		in.Chars = nil // ⌘V types no "v"
		// nor is it a V for the game
		in.Letters, in.LettersHeld = [26]bool{}, [26]bool{}
	}
	return in
}

// repeating is whether k was pressed this frame or has been held long
// enough to repeat, as a held key does when typing.
func repeating(k ebiten.Key) bool {
	const delay, every = 30, 3 // frames
	d := inpututil.KeyPressDuration(k)
	return d == 1 || d >= delay && (d-delay)%every == 0
}

// How keys are named in hints.
const (
	KeyMove      = "方向鍵"
	KeyUpDown    = "↑↓"
	KeyLeftRight = "←→"
	KeyConfirm   = "空白鍵"
	KeyCancel    = "X"
	KeyEsc       = "ESC"
	KeyTab       = "Tab"
)

// Hint is one key and what it does, as a screen's footer shows it.
type Hint struct{ Key, Does string }

// Hints is a footer line: "空白鍵 確認　ESC 返回".
func Hints(hs ...Hint) string {
	parts := make([]string, len(hs))
	for i, h := range hs {
		parts[i] = h.Key + " " + h.Does
	}
	return strings.Join(parts, "　")
}

// DrawHints draws a footer line at the bottom of the screen.
func DrawHints(dst *ebiten.Image, hs ...Hint) {
	Text(dst, Hints(hs...), ScreenW/2, ScreenH-24, Style{Color: ColDim, Align: AlignCenter})
}
