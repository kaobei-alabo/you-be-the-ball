package ui

import (
	"image"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
)

// Item is one line of a List.
type Item struct {
	Label    string
	Value    string // shown on the right, e.g. a setting's value
	Disabled bool   // shown dimmed and skipped by the cursor
}

// List is a column of items with a cursor, moved with Up and Down.
type List struct {
	Items  []Item
	Cursor int
}

// Update moves the cursor; it returns the item chosen with Confirm, if any.
func (l *List) Update(in Input) (chosen int, ok bool) {
	if len(l.Items) == 0 {
		return 0, false
	}
	l.Cursor = l.fit(l.Cursor, 1)
	switch {
	case in.Is(Up):
		l.Cursor = l.fit(l.Cursor-1, -1)
	case in.Is(Down):
		l.Cursor = l.fit(l.Cursor+1, 1)
	case in.Is(Confirm):
		if !l.Items[l.Cursor].Disabled {
			return l.Cursor, true
		}
	}
	return 0, false
}

// fit is i wrapped into the list and moved by step past disabled items; i
// itself when every item is disabled.
func (l *List) fit(i, step int) int {
	n := len(l.Items)
	for range n {
		i = (i%n + n) % n
		if !l.Items[i].Disabled {
			return i
		}
		i += step
	}
	return (i%n + n) % n
}

// Rows of a list are this far apart.
const RowH = 24

// Draw draws the list with its top-left at (x, y), w wide.
func (l *List) Draw(dst *ebiten.Image, x, y, w int) {
	for i, it := range l.Items {
		ry := y + i*RowH
		c := ColText
		switch {
		case it.Disabled:
			c = ColDisabled
		case i == l.Cursor:
			c = ColGold
			Fill(dst, image.Rect(x-8, ry-2, x+w+8, ry+RowH-4), ColBevelHi)
			Fill(dst, image.Rect(x-7, ry-1, x+w+7, ry+RowH-5), ColPanel)
		}
		Text(dst, it.Label, float64(x), float64(ry+2), Style{Color: c})
		if it.Value != "" {
			Text(dst, it.Value, float64(x+w), float64(ry+2), Style{Color: c, Align: AlignRight})
		}
	}
}

// Field is a line of text being typed.
type Field struct {
	Text string
	Max  int // in characters; 0 is no limit
}

// Update types what in carries: characters, Backspace, and a paste of
// pasted (the clipboard's text, or "" if none). It reports whether the text
// changed.
func (f *Field) Update(in Input, pasted string) bool {
	before := f.Text
	add := string(in.Chars)
	if in.Paste {
		add += pasted
	}
	for _, r := range add {
		if r < ' ' || r == utf8.RuneError {
			continue // control characters and newlines from a paste
		}
		if f.Max > 0 && utf8.RuneCountInString(f.Text) >= f.Max {
			break
		}
		f.Text += string(r)
	}
	if in.Backspace && f.Text != "" {
		_, size := utf8.DecodeLastRuneInString(f.Text)
		f.Text = f.Text[:len(f.Text)-size]
	}
	return f.Text != before
}

// Draw draws the field as a box with its top-left at (x, y), w wide, and a
// caret after the text. Text too long for the box shows its end.
func (f *Field) Draw(dst *ebiten.Image, x, y, w int) {
	Panel(dst, image.Rect(x, y, x+w, y+RowH))
	s := f.Text
	for s != "" && Width(nil, s+"_") > float64(w-12) {
		_, size := utf8.DecodeRuneInString(s)
		s = s[size:]
	}
	Text(dst, s+"_", float64(x+6), float64(y+4), Style{})
}
