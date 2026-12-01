package render

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// colRosterBG backs the bottom strip.
var colRosterBG = colShadow

// drawRoster paints one cell per character at the bottom [spec 8.2, 15.1].
// Up to 14 characters get portrait, name and tag in one row; more switch to
// the compact two-row cells (name wrapped beside the portrait, only the
// local player tagged, over the portrait foot). me is highlighted in gold.
func (r *Renderer) drawRoster(dst *ebiten.Image, s sim.State, tags []Tag, me sim.ActorID) {
	area := sim.Court.Roster
	fillRect(dst, area.X, area.Y, area.W, area.H, colRosterBG)
	order := view.RosterOrder(s)
	face := r.Art.Font
	for i, cell := range view.RosterLayout(len(order), area) {
		id := order[i]
		isMe := id == me
		r.drawPortrait(dst, s, id, cell.Portrait)
		nameCol := colText
		if cell.Compact && isMe {
			nameCol = colGold
		}
		for li, line := range view.NameLines(r.Chars[id].NameZH, cell) {
			box := cell.Name
			box.Y += float64(li) * view.FontPx
			drawInBox(dst, face, line, box, cell.Centered, style(nameCol).scaled(textBody))
		}
		if !cell.ShowTag || (cell.TagP1Only && !isMe) {
			continue
		}
		tagCol := colDim
		if isMe {
			tagCol = colGold
		}
		drawInBox(dst, face, rosterTag(s, tags, id), cell.Tag, cell.Centered || cell.Compact, style(tagCol))
	}
}

func (r *Renderer) drawPortrait(dst *ebiten.Image, s sim.State, id sim.ActorID, at sim.Vec) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(at.X, at.Y)
	dst.DrawImage(r.Art.Characters[id].Portrait, op)
	crown, collar := view.RosterOverlays(s, id)
	if crown {
		dst.DrawImage(r.Art.Crown, op)
	}
	if collar {
		dst.DrawImage(r.Art.Collar, op)
	}
}
