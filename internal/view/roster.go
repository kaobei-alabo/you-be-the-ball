package view

import (
	"you-be-the-ball-cpn/internal/art"
	"you-be-the-ball-cpn/internal/sim"
	"you-be-the-ball-cpn/internal/ui"
)

// Roster layout constants [spec 8.2].
const (
	PortraitSize   = art.PortraitW // portraits are 16×16
	singleRowMax   = 14            // up to this many characters fit one row
	textLineH      = 12            // height reserved for one line of UI text
	singlePadTop   = 3             // gap above the portrait, single row
	singlePortGap  = 2             // portrait → name, single row
	doubleLineH    = 11            // text line pitch, two-row mode
	doublePortGapX = 2             // portrait → text, two-row mode
)

// Cell is one character's slot in the roster strip.
type Cell struct {
	Rect     sim.Rect
	Portrait sim.Vec  // top-left of the 16×16 portrait
	Name     sim.Rect // box for the Chinese name
	Tag      sim.Rect // box for "P1" / "NPC"
	Centered bool     // true: centre text in its box; false: left-align
}

// RosterOrder lists actors boss first, then P1, then roster order [spec 8.2].
func RosterOrder(s sim.State) []sim.ActorID {
	order := make([]sim.ActorID, 0, len(s.Actors))
	used := make([]bool, len(s.Actors))
	add := func(id sim.ActorID) {
		if int(id) >= 0 && int(id) < len(used) && !used[id] {
			used[id] = true
			order = append(order, id)
		}
	}
	for i, a := range s.Actors {
		if a.Role == sim.RoleBoss {
			add(sim.ActorID(i))
		}
	}
	add(s.P1)
	for i := range s.Actors {
		add(sim.ActorID(i))
	}
	return order
}

// RosterTag is the operator tag under a portrait.
func RosterTag(s sim.State, id sim.ActorID) string {
	if id == s.P1 {
		return ui.TagP1
	}
	return ui.TagNPC
}

// RosterOverlays says which overlays a portrait gets: the boss always wears
// the crown; employees currently in the outfield wear the collar.
func RosterOverlays(s sim.State, id sim.ActorID) (crown, collar bool) {
	a := s.Actors[id]
	return a.Role == sim.RoleBoss, a.Role == sim.RoleEmployee && a.Zone == sim.ZoneOuter
}

// RosterLayout places n cells inside area: one row up to 14, else two
// rows filled left to right, top to bottom.
func RosterLayout(n int, area sim.Rect) []Cell {
	if n <= 0 {
		return nil
	}
	rows := 1
	if n > singleRowMax {
		rows = 2
	}
	cols := (n + rows - 1) / rows
	w := float64(int(area.W) / cols)
	h := float64(int(area.H) / rows)
	x0 := area.X + float64(int(area.W-w*float64(cols))/2)
	cells := make([]Cell, n)
	for i := range cells {
		r := sim.Rect{X: x0 + w*float64(i%cols), Y: area.Y + h*float64(i/cols), W: w, H: h}
		cells[i] = layoutCell(r, rows == 1)
	}
	return cells
}

func layoutCell(r sim.Rect, single bool) Cell {
	if single {
		return Cell{
			Rect:     r,
			Portrait: sim.Vec{X: r.X + float64(int(r.W-PortraitSize)/2), Y: r.Y + singlePadTop},
			Name:     sim.Rect{X: r.X, Y: r.Y + singlePadTop + PortraitSize + singlePortGap, W: r.W, H: textLineH},
			Tag:      sim.Rect{X: r.X, Y: r.Y + singlePadTop + PortraitSize + singlePortGap + textLineH, W: r.W, H: textLineH},
			Centered: true,
		}
	}
	tx := r.X + PortraitSize + doublePortGapX
	return Cell{
		Rect:     r,
		Portrait: sim.Vec{X: r.X, Y: r.Y + float64(int(r.H-PortraitSize)/2)},
		Name:     sim.Rect{X: tx, Y: r.Y, W: r.Right() - tx, H: doubleLineH},
		Tag:      sim.Rect{X: tx, Y: r.Y + doubleLineH, W: r.Right() - tx, H: doubleLineH},
	}
}
