package view

import (
	"strings"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ui"
)

// Roster layout constants [spec 8.2, 16.1]. The strip is sim.Court.Roster
// (80 px high): one row of 40×40 portraits with a 12 px name and tag under
// each, or — above singleRowMax characters — a compact two-row grid.
const (
	singleRowMax = 14 // up to this many characters fit one row
	singleMaxW   = 64 // widest single-row cell (few characters)
	FontPx       = 12 // pixel height and CJK glyph width of art.Art.Font at 1×
	singlePadTop = 2  // gap above the portrait
	singleGap    = 2  // gap between portrait, name and tag
	compactPadX  = 2  // portrait inset in a compact cell
	compactGapX  = 2  // portrait → name in a compact cell
	compactLines = 2  // name lines in a compact cell
)

// Cell is one character's slot in the roster strip.
type Cell struct {
	Rect      sim.Rect
	Portrait  sim.Vec  // top-left of the portrait (art.PortraitW × art.PortraitH)
	Name      sim.Rect // box for the Chinese name
	Tag       sim.Rect // box for "P1" / "NPC"
	Centered  bool     // true: centre text in its box; false: left-align
	Compact   bool     // fallback layout for more than singleRowMax characters
	NameLines int      // lines the name may take inside Name
	ShowTag   bool     // false when the cell has no room for a tag
	TagP1Only bool     // Compact: only P1's tag is drawn, over the portrait foot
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

// RosterLayout places n cells inside area: one row up to 14 characters,
// else a compact two-row grid filled left to right, top to bottom.
func RosterLayout(n int, area sim.Rect) []Cell {
	return RosterLayoutFor(n, area, art.PortraitW, art.PortraitH)
}

// RosterLayoutFor is RosterLayout for portraits of size pw×ph.
func RosterLayoutFor(n int, area sim.Rect, pw, ph int) []Cell {
	if n <= 0 {
		return nil
	}
	rows := 1
	if n > singleRowMax {
		rows = 2
	}
	cols := (n + rows - 1) / rows
	w := float64(int(area.W) / cols)
	if rows == 1 && w > singleMaxW {
		w = singleMaxW
	}
	h := float64(int(area.H) / rows)
	x0 := area.X + float64(int(area.W-w*float64(cols))/2)
	cells := make([]Cell, n)
	for i := range cells {
		r := sim.Rect{X: x0 + w*float64(i%cols), Y: area.Y + h*float64(i/cols), W: w, H: h}
		cells[i] = layoutCell(r, rows == 1, float64(pw), float64(ph))
	}
	return cells
}

func layoutCell(r sim.Rect, single bool, pw, ph float64) Cell {
	if single {
		y := r.Y + singlePadTop
		nameY := y + ph + singleGap
		return Cell{
			Rect:      r,
			Portrait:  sim.Vec{X: r.X + float64(int(r.W-pw)/2), Y: y},
			Name:      sim.Rect{X: r.X, Y: nameY, W: r.W, H: FontPx},
			Tag:       sim.Rect{X: r.X, Y: nameY + FontPx + singleGap, W: r.W, H: FontPx},
			Centered:  true,
			NameLines: 1,
			ShowTag:   true,
		}
	}
	px := r.X + compactPadX
	py := r.Y + float64(int(r.H-ph)/2)
	tx := px + pw + compactGapX
	return Cell{
		Rect:      r,
		Portrait:  sim.Vec{X: px, Y: py},
		Name:      sim.Rect{X: tx, Y: r.Y, W: r.Right() - tx, H: compactLines * FontPx},
		Tag:       sim.Rect{X: px, Y: py + ph - FontPx, W: pw, H: FontPx},
		Compact:   true,
		NameLines: compactLines,
		ShowTag:   true,
		TagP1Only: true,
	}
}

// EstimateWidth estimates the pixel width of s in a CJK pixel font whose
// full-width glyphs are glyphPx wide: CJK runes take glyphPx, others half.
func EstimateWidth(s string, glyphPx int) float64 {
	w := 0
	for _, r := range s {
		if r >= 0x2E80 {
			w += glyphPx
		} else {
			w += (glyphPx + 1) / 2
		}
	}
	return float64(w)
}

// NameLines splits a character name into the lines drawn in c.Name. A
// single-row cell keeps one line (the renderer shrinks it to fit); a
// compact cell wraps to the box width.
func NameLines(name string, c Cell) []string {
	if c.NameLines <= 1 {
		return []string{name}
	}
	m := func(s string) float64 { return EstimateWidth(s, FontPx) }
	return WrapLines(name, c.Name.W, m)
}

// WrapLines breaks s into lines no wider than maxW according to measure.
// CJK text breaks between any two runes; Latin text prefers spaces. A single
// rune wider than maxW still gets its own line. Never returns an empty slice.
func WrapLines(s string, maxW float64, measure func(string) float64) []string {
	var lines []string
	cur := ""
	for _, r := range s {
		next := cur + string(r)
		if cur != "" && measure(next) > maxW {
			if i := strings.LastIndexByte(cur, ' '); i > 0 && r != ' ' {
				lines = append(lines, cur[:i])
				cur = cur[i+1:] + string(r)
				continue
			}
			lines = append(lines, strings.TrimRight(cur, " "))
			cur = strings.TrimLeft(string(r), " ")
			continue
		}
		cur = next
	}
	return append(lines, cur)
}
