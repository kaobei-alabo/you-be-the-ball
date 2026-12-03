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
//   - Every other key is the game's own.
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
}

// Is is whether a was pressed this frame.
func (in Input) Is(a Action) bool { return in.Pressed[a] }

// Holds is whether a is held down.
func (in Input) Holds(a Action) bool { return in.Held[a] }

// Any is whether any key at all is pressed or held, typing included.
func (in Input) Any() bool {
	for a := range actionCount {
		if in.Pressed[a] || in.Held[a] {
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

// Read reads this frame's keys.
func Read() Input {
	var in Input
	for a := range actionCount {
		in.Pressed[a], in.Held[a] = pressed(a), held(a)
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
