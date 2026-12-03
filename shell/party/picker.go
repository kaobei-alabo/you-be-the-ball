package party

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The character picker: the cast as portraits in a grid, the one under the
// cursor standing large beside it. A character someone else has is shown
// greyed with their name; this player's own is framed in green.
const (
	pickerCols     = 7
	pickerTop      = 56
	pickerGridX    = 152
	pickerCell     = 86
	pickerRowH     = 124
	pickerPreviewX = 76
)

// owner is who in s has character id, if anyone.
func owner(s session.State, id string) (session.Member, bool) {
	for _, m := range s.Members {
		if m.Char == id {
			return m, true
		}
	}
	return session.Member{}, false
}

func (l *lobbyScreen) updateChar(a *App, in ui.Input, s session.State) {
	n := len(a.cfg.Cast)
	if in.Esc || n == 0 || plays(s, a.Me()) {
		l.mode = modeRows
		return
	}
	switch {
	case in.Is(ui.Left):
		l.char = (l.char - 1 + n) % n
	case in.Is(ui.Right):
		l.char = (l.char + 1) % n
	case in.Is(ui.Up):
		if l.char >= pickerCols {
			l.char -= pickerCols
		}
	case in.Is(ui.Down):
		l.char = min(l.char+pickerCols, n-1)
	case in.Is(ui.Confirm):
		c := a.cfg.Cast[l.char]
		if m, taken := owner(s, c.ID); taken && m.Peer != a.Me() {
			return // someone else's: the cursor stays for another try
		}
		a.room.Do(session.Command{Op: session.OpChar, Char: c.ID})
		a.settings.Char = c.ID
		a.save()
		l.mode = modeRows
	}
}

func (l *lobbyScreen) drawPicker(a *App, dst *ebiten.Image, s session.State) {
	ui.Dim(dst)
	ui.Panel(dst, image.Rect(8, 8, ui.ScreenW-8, ui.ScreenH-28))
	ui.Text(dst, PickerTitle, ui.ScreenW/2, 16, ui.Style{Face: ui.Title(), Color: ui.ColGold, Align: ui.AlignCenter, Shadow: true})
	if len(a.cfg.Cast) == 0 {
		return
	}
	cur := a.cfg.Cast[min(l.char, len(a.cfg.Cast)-1)]
	ui.Fill(dst, image.Rect(pickerPreviewX-56, pickerTop+8, pickerPreviewX+56, pickerTop+140), colFloor)
	ui.DrawStanding(dst, cur.ID, pickerPreviewX, pickerTop+136, ui.Person{Scale: 2})
	ui.Text(dst, cur.NameZH, pickerPreviewX, pickerTop+150, ui.Style{Face: ui.Title(), Color: ui.ColGold, Align: ui.AlignCenter})
	ui.Text(dst, cur.NameEN, pickerPreviewX, pickerTop+182, ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
	status, col := PickerFree, color.Color(ui.ColGreen)
	if m, taken := owner(s, cur.ID); taken {
		if m.Peer == a.Me() {
			status = PickerMine
		} else {
			status, col = fmt.Sprintf(PickerTakenFmt, m.Name), ui.ColDim
		}
	}
	ui.Text(dst, fit(status, 136), pickerPreviewX, pickerTop+202, ui.Style{Color: col, Align: ui.AlignCenter})

	for i, c := range a.cfg.Cast {
		x := pickerGridX + (i%pickerCols)*pickerCell
		y := pickerTop + (i/pickerCols)*pickerRowH
		m, taken := owner(s, c.ID)
		others := taken && m.Peer != a.Me()
		frame := color.Color(nil)
		switch {
		case i == l.char:
			frame = ui.ColGold
		case taken && !others:
			frame = ui.ColGreen
		}
		if frame != nil {
			ui.Fill(dst, image.Rect(x-2, y-2, x+82, y+82), frame)
		}
		ui.Fill(dst, image.Rect(x, y, x+80, y+80), colFloor)
		ui.DrawPortrait(dst, c.ID, x, y, ui.Person{Scale: 2, Faded: others})
		nameCol := ui.ColText
		switch {
		case others:
			nameCol = ui.ColDisabled
		case i == l.char:
			nameCol = ui.ColGold
		}
		ui.Text(dst, c.NameZH, float64(x+40), float64(y+84), ui.Style{Color: nameCol, Align: ui.AlignCenter})
		if taken {
			who := m.Name
			if !others {
				who = TagMe
			}
			ui.Text(dst, fit(who, pickerCell-6), float64(x+40), float64(y+100), ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
		}
	}
}
