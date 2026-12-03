package party

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/session"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// The stage: everyone in the room standing in their character, in the order
// they joined, then a shadow for each computer seat asked for.
const (
	stageTop    = 48
	stageBottom = 224
	stageX0     = 16
	stageX1     = ui.ScreenW - 16
	floorH      = 54
	// bigStage is the most people the stage shows at twice the size.
	bigStage = 7
	// shadowOf is the character a computer seat's shadow is drawn from.
	shadowOf = "roy"
)

var (
	colFloor     = color.RGBA{0x20, 0x26, 0x3a, 0xff}
	colFloorEdge = color.RGBA{0x2c, 0x34, 0x50, 0xff}
)

// stageTag is the line under a member's name.
type stageTag struct {
	text   string
	colour color.Color
}

// tagOf says what a member is doing, or else who they are playing.
func tagOf(a *App, l *lobbyScreen, s session.State, m session.Member) stageTag {
	dim := stageTag{charName(a, m.Char), ui.ColDim}
	switch {
	case m.Away:
		return stageTag{TagAway, ui.ColRed}
	case s.Match != nil:
		if plays(s, m.Peer) {
			return stageTag{TagPlaying, ui.ColGreen}
		}
		return stageTag{TagWatches, ui.ColDim}
	case l != nil && l.mode == modePick:
		if slices.Contains(l.picked, m.Peer) {
			return stageTag{TagPlays, ui.ColGreen}
		}
		return stageTag{TagWatches, ui.ColDim}
	case len(s.Picked) > 0:
		if slices.Contains(s.Picked, m.Peer) {
			return stageTag{TagPlays, ui.ColGreen}
		}
		return stageTag{TagWatches, ui.ColDim}
	}
	return dim
}

// drawStage draws the room's members on the stage. l is the lobby, for its
// cursor and the pick being made; nil elsewhere.
func drawStage(a *App, dst *ebiten.Image, s session.State, l *lobbyScreen) {
	ui.Panel(dst, image.Rect(stageX0, stageTop, stageX1, stageBottom))
	ui.Fill(dst, image.Rect(stageX0+1, stageBottom-floorH, stageX1-1, stageBottom-1), colFloor)
	ui.Fill(dst, image.Rect(stageX0+1, stageBottom-floorH-2, stageX1-1, stageBottom-floorH), colFloorEdge)

	n := len(s.Members) + bots(s)
	if n == 0 {
		return
	}
	scale := 2
	if n > bigStage {
		scale = 1
	}
	slot := min((stageX1-stageX0-16)/n, ui.StandingSize(scale).X+56)
	x := (stageX0+stageX1)/2 - slot*n/2 + slot/2
	feet := stageBottom - floorH + 14
	cursor := -1
	if l != nil && (l.mode == modePick || l.mode == modeKick) {
		cursor = l.stage
	}
	for i, m := range s.Members {
		cx := x + i*slot
		if i == cursor {
			drawStageCursor(dst, cx, feet-ui.StandingSize(scale).Y-14)
		} else if m.Peer == s.Host {
			ui.Text(dst, TagHost, float64(cx), float64(feet-ui.StandingSize(scale).Y-16), ui.Style{Color: ui.ColGold, Align: ui.AlignCenter})
		}
		ui.DrawStanding(dst, m.Char, cx, feet, ui.Person{Scale: scale, Faded: m.Away})
		name := m.Name
		if m.Peer == a.Me() {
			name += "（" + TagMe + "）"
		}
		nameCol := ui.ColText
		if m.Away {
			nameCol = ui.ColDisabled
		}
		ui.Text(dst, fit(name, slot-4), float64(cx), float64(feet+4), ui.Style{Color: nameCol, Align: ui.AlignCenter})
		tag := tagOf(a, l, s, m)
		ui.Text(dst, fit(tag.text, slot-4), float64(cx), float64(feet+20), ui.Style{Color: tag.colour, Align: ui.AlignCenter})
	}
	for b := range bots(s) {
		cx := x + (len(s.Members)+b)*slot
		ui.DrawStanding(dst, shadowOf, cx, feet, ui.Person{Scale: scale, Shadow: true})
		ui.Text(dst, fmt.Sprintf(LobbyBotsFmt, b+1), float64(cx), float64(feet+4), ui.Style{Color: ui.ColDim, Align: ui.AlignCenter})
		ui.Text(dst, fit(TagBot, slot-4), float64(cx), float64(feet+20), ui.Style{Color: ui.ColDisabled, Align: ui.AlignCenter})
	}
}

// drawStageCursor marks the member the cursor is on: a gold arrow over
// their head.
func drawStageCursor(dst *ebiten.Image, cx, y int) {
	for i := range 5 {
		ui.Fill(dst, image.Rect(cx-5+i, y+i, cx+6-i, y+i+1), ui.ColGold)
	}
}

// fit is s cut to fit w pixels, with an ellipsis when cut.
func fit(s string, w int) string {
	if ui.Width(nil, s) <= float64(w) {
		return s
	}
	for s != "" && ui.Width(nil, s+"…") > float64(w) {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s + "…"
}

// drawMembers is the Tab overlay: who is in the room, held during a match
// [spec Q19], as portrait cards in two columns.
func drawMembers(a *App, dst *ebiten.Image) {
	s := a.room.State()
	ui.Dim(dst)
	const cardW, cardH, gap = 220, 48, 8
	rows := (len(s.Members) + 1) / 2
	w, h := 2*cardW+3*gap, rows*(cardH+gap)+gap+28
	left, top := (ui.ScreenW-w)/2, (ui.ScreenH-h)/2
	ui.Panel(dst, image.Rect(left, top, left+w, top+h))
	ui.Text(dst, fmt.Sprintf(LobbyMembersFmt, len(s.Members), len(a.cfg.Cast)), ui.ScreenW/2, float64(top+8), ui.Style{Color: ui.ColGold, Align: ui.AlignCenter})
	for i, m := range s.Members {
		x := left + gap + (i%2)*(cardW+gap)
		y := top + 28 + (i/2)*(cardH+gap)
		ui.Fill(dst, image.Rect(x, y, x+cardW, y+cardH), colFloor)
		ui.DrawPortrait(dst, m.Char, x+4, y+4, ui.Person{Faded: m.Away})
		name := m.Name
		if m.Peer == a.Me() {
			name += "（" + TagMe + "）"
		}
		ui.Text(dst, fit(name, cardW-56), float64(x+52), float64(y+6), ui.Style{})
		tag := tagOf(a, nil, s, m)
		if m.Peer == s.Host {
			tag.text += "・" + TagHost
		}
		ui.Text(dst, fit(tag.text, cardW-56), float64(x+52), float64(y+24), ui.Style{Color: tag.colour})
	}
}
