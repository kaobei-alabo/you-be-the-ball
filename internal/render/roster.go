package render

import (
	"github.com/hajimehoshi/ebiten/v2"

	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/view"
)

// colRosterBG backs the bottom strip.
var colRosterBG = colShadow

// drawRoster paints one cell per character at the bottom [spec 8.2].
func (r *Renderer) drawRoster(dst *ebiten.Image, s sim.State) {
	area := sim.Court.Roster
	fillRect(dst, area.X, area.Y, area.W, area.H, colRosterBG)
	order := view.RosterOrder(s)
	for i, cell := range view.RosterLayout(len(order), area) {
		id := order[i]
		r.drawPortrait(dst, s, id, cell.Portrait)
		drawInBox(dst, r.Art.Font, r.Chars[id].NameZH, cell.Name, cell.Centered, style(colText))
		tagCol := colDim
		if id == s.P1 {
			tagCol = colGold
		}
		drawInBox(dst, r.Art.Font, view.RosterTag(s, id), cell.Tag, cell.Centered, style(tagCol))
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
