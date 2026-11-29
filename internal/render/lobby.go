package render

import (
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/internal/ui"
	"github.com/kaobei-alabo/you-be-the-ball/internal/view"
)

const (
	lobbyBackdrop = 0.86
	lobbyFrame    = 2.0 // focus frame thickness
	lobbyArrowGap = 12.0
	arrowLeft     = "◀" // both Fusion Pixel fonts have these glyphs
	arrowRight    = "▶"
)

// colDisabled greys out menu entries that cannot be chosen yet.
var colDisabled = color.RGBA{0x62, 0x68, 0x78, 0xff}

// drawLobby paints the character-select room [spec 18.4].
func (r *Renderer) drawLobby(dst *ebiten.Image, v View) {
	dst.DrawImage(r.Art.Court, nil)
	overlay(dst, lobbyBackdrop)
	cx := float64(sim.ScreenW) / 2
	drawShadowed(dst, r.Art.Font, ui.LobbyTitle, cx, view.LobbyTitleY, style(colGold).scaled(textHeading))
	r.drawSeatCards(dst, v.Lobby, v.Flow.Cursor == scene.LobbyCard)
	r.drawLobbyRows(dst, v.Lobby, v.Flow.Cursor)
	btn := v.Flow.Cursor - scene.LobbyStart
	if btn < 0 {
		btn = -1
	}
	r.drawButtons(dst, []string{ui.LobbyStart, ui.LobbyBack}, btn, view.LobbyButtonY)
	hintCol := colText
	if v.Flow.Cursor == scene.LobbyCard {
		hintCol = colGold
	}
	drawShadowed(dst, r.Art.Font, view.LobbyHintFor(v.Flow.Cursor), cx, view.LobbyHintY, style(hintCol))
}

// charIndex maps a character id to its roster index (= art index).
func (r *Renderer) charIndex(id string) int {
	for i, c := range r.Chars {
		if c.ID == id {
			return i
		}
	}
	return -1
}

func (r *Renderer) drawSeatCards(dst *ebiten.Image, st lobby.State, focused bool) {
	for i, card := range view.LobbyCards(len(st.Slots)) {
		slot := st.Slots[i]
		rc := card.Rect
		own := slot.Player == lobby.Host
		fillRect(dst, rc.X, rc.Y, rc.W, rc.H, colPanel)
		var frame color.Color = colBevelHi
		if own {
			frame = colDim
			if focused {
				frame = colGold
			}
		}
		drawFrame(dst, rc, frame, lobbyFrame)
		if ci := r.charIndex(slot.Char); ci >= 0 {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(2, 2)
			op.GeoM.Translate(card.Portrait.X, card.Portrait.Y)
			dst.DrawImage(r.Art.Characters[ci].Portrait, op)
			drawInBox(dst, r.Art.Font, r.Chars[ci].NameZH, card.Name, true, style(colText))
		}
		labelCol := colDim
		if own {
			labelCol = colGold
		}
		drawInBox(dst, r.Art.Font, view.SeatLabel(slot.Player), card.Label, true, style(labelCol))
		if slot.Human() {
			r.drawPickArrows(dst, card, pickArrowColour(own, focused))
		}
		if slot.Human() && slot.Player != lobby.Host && slot.Ready {
			drawShadowedLeft(dst, r.Art.Font, ui.SeatReady, card.Portrait.X+2, card.Portrait.Y+2, style(colGreen))
		}
	}
}

// drawPickArrows marks a human's card with ◀ ▶ beside the name: that
// player changes character with ←→ [spec 18.4].
func (r *Renderer) drawPickArrows(dst *ebiten.Image, card view.LobbyCard, c color.Color) {
	l, rt := view.LobbyPickArrows(card)
	y := l.Y - view.FontPx/2
	drawShadowed(dst, r.Art.Font, arrowLeft, l.X, y, style(c))
	drawShadowed(dst, r.Art.Font, arrowRight, rt.X, y, style(c))
}

// pickArrowColour: gold on the local player's focused card, plain on it
// otherwise, dim on other players' cards.
func pickArrowColour(own, focused bool) color.Color {
	switch {
	case own && focused:
		return colGold
	case own:
		return colText
	}
	return colDim
}

// drawFrame paints a hollow rectangle border of thickness t.
func drawFrame(dst *ebiten.Image, rc sim.Rect, c color.Color, t float64) {
	fillRect(dst, rc.X, rc.Y, rc.W, t, c)
	fillRect(dst, rc.X, rc.Y+rc.H-t, rc.W, t, c)
	fillRect(dst, rc.X, rc.Y, t, rc.H, c)
	fillRect(dst, rc.X+rc.W-t, rc.Y, t, rc.H, c)
}

func (r *Renderer) drawLobbyRows(dst *ebiten.Image, st lobby.State, focus int) {
	rows := [view.LobbyRowCount]struct{ label, value string }{
		{ui.LobbyHeadCount, strconv.Itoa(st.HeadCount())},
		{ui.LobbyDifficulty, difficultyName(lobby.DifficultyOf(st.Rules))},
		{ui.LobbyBallSpeed, view.SpeedText(st.Rules.BallSpeed)},
		{ui.LobbySlowdown, view.SlowdownText(st.Rules.BallSlowdown)},
	}
	face := r.Art.Font
	for i, row := range rows {
		y := view.LobbyRowY(i)
		col, label := colDim, "  "+row.label
		if focus == scene.LobbyHeadCount+i {
			col, label = colGold, cursorMark+row.label
		}
		drawShadowedLeft(dst, face, label, view.LobbyLabelX-textWidth(face, cursorMark), y, style(col))
		val := textWidth(face, row.value)
		vx := view.LobbyValueCX
		drawShadowed(dst, face, row.value, vx, y, style(colText))
		drawShadowed(dst, face, arrowLeft, vx-val/2-lobbyArrowGap, y, style(col))
		drawShadowed(dst, face, arrowRight, vx+val/2+lobbyArrowGap, y, style(col))
	}
}

func difficultyName(d lobby.Difficulty) string {
	switch d {
	case lobby.DiffEasy:
		return ui.DiffEasy
	case lobby.DiffNormal:
		return ui.DiffNormal
	case lobby.DiffHard:
		return ui.DiffHard
	}
	return ui.DiffCustom
}
