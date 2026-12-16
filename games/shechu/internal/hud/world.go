package hud

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// drawn is a unit's head point on the screen, for drawing far to near.
type drawn struct {
	i      int
	sx, sy float64
}

// DrawWorld draws, straight on dst at scale k and snapped to dst pixels,
// what floats over the 3D picture: padlock plates and bars over buildings,
// head bars over 社畜 and hurt minions with their status icons (far to
// near, so a unit behind a building is still marked), the effects' 2D
// stamps, and the damage numbers on top.
func (h *HUD) DrawWorld(dst *ebiten.Image, f *view.Frame, p Projector, k int) {
	if f.Pick != nil {
		return // the pick screen covers the world
	}
	h.buildings(dst, f, p, float64(k))
	h.order = h.order[:0]
	for i := range f.Units {
		u := &f.Units[i]
		if u.Alpha <= 0 || u.Down {
			continue // a downed unit has no bar
		}
		if sx, sy, ok := p.Project(u.X, u.Y, unitH(u.Kind)+barAbove); ok {
			h.order = append(h.order, drawn{i, math.Round(sx), math.Round(sy)})
		}
	}
	slices.SortFunc(h.order, func(a, b drawn) int { return int(a.sy - b.sy) })
	mineFirst(h.order, f.Units)
	fs := h.facesAt(k)
	kk := float64(k)
	h.campBars = h.campBars[:0]
	for _, d := range h.order { // minions and creatures first: a 社畜's bar and name are never under theirs
		if u := &f.Units[d.i]; u.Kind != world.KindHero {
			bw, bh, c := float64(minionBarW), float64(minionBarH), color.Color(colTeam[min(int(u.Team), 2)])
			show := u.MaxHP > 0 && u.HP < u.MaxHP
			y := d.sy
			if u.Kind >= world.KindCopier { // a creature: wider, green, whenever its camp fights
				bw, bh, c = creatureBarW, creatureBarH, colCamp
				show = u.MaxHP > 0 && (show || u.Status&uint32(rules.UnitAwake) != 0)
				if show {
					y = h.creatureBarY(f, d.sx, d.sy, bw*kk, bh*kk, kk, fs)
				}
			}
			if show {
				w, hh := bw*kk, bh*kk
				bar(dst, d.sx-math.Round(w/2), y-hh, w, hh, kk, float64(u.HP)/float64(u.MaxHP), c, colFrame)
			}
			h.headIcons(dst, u, d.sx, y-bh*kk-2*kk, kk)
		}
	}
	h.nameBoxes = h.nameBoxes[:0]
	for _, d := range h.order {
		if u := &f.Units[d.i]; u.Kind == world.KindHero {
			sx, sy := h.clearOfLabels(d.sx, d.sy, kk, fs)
			h.heroBar(dst, u, shieldOf(f, u), sx, sy, k, fs)
			iy := sy - heroBarH*kk - 2*kk - ui.LineHeight(fs.name)
			h.headIcons(dst, u, sx, iy, kk)
			h.nameBoxes[len(h.nameBoxes)-1].y0 = iy - iconPx*kk // shouts keep off the icons too
		}
	}
	h.stamps(dst, f, p, k, fs)
	h.numbers(dst, f, p, k, fs)
}

// creatureBarY is the bottom of a creature's w by hh bar centred on x,
// from its head point y: there, unless it would cross the place of a
// 社畜's head bar and name (drawn later, at its own head point) or a
// creature bar already drawn; then stepped up above that one, at most
// creatureBarDodges times. In a mug fight three bars and the 社畜's name
// used to run through each other (the look review of M5).
func (h *HUD) creatureBarY(f *view.Frame, x, y, w, hh, k float64, fs *faceSet) float64 {
	lw := heroBarW*k + 24*k
	tall := heroBarH*k + 2*k + ui.LineHeight(fs.name) + iconPx*k // its status icons too
	for range creatureBarDodges {
		hit := false
		for _, d := range h.order {
			if f.Units[d.i].Kind != world.KindHero {
				continue
			}
			if x-w/2 < d.sx+lw/2 && d.sx-lw/2 < x+w/2 && y-hh < d.sy && d.sy-tall < y {
				y, hit = d.sy-tall-k, true
			}
		}
		for _, b := range h.campBars {
			if x-w/2 < b.x1 && b.x0 < x+w/2 && y-hh < b.y1 && b.y0 < y {
				y, hit = b.y0-k, true
			}
		}
		if !hit {
			break
		}
	}
	h.campBars = append(h.campBars, nameBox{x - w/2, y - hh, x + w/2, y})
	return y
}

// nameBox is the screen box of a 社畜's head bar and name, which shouts
// keep clear of (stamps).
type nameBox struct{ x0, y0, x1, y1 float64 }

// clearOfNames is y moved up, a line at a time (at most stampDodges), until
// a w by lh box centred on x at y overlaps no 社畜's name or bar, nor a
// creature's bar.
func (h *HUD) clearOfNames(x, y, w, lh float64) float64 {
	for range stampDodges {
		hit := false
		for _, boxes := range [2][]nameBox{h.nameBoxes, h.campBars} {
			for _, b := range boxes {
				if !hit && x-w/2 < b.x1 && b.x0 < x+w/2 && y < b.y1 && b.y0 < y+lh {
					y, hit = b.y0-lh-1, true
				}
			}
		}
		if !hit {
			break
		}
	}
	return y
}

// clearOfLabels is where a 社畜's head bar goes, bottom centre, given its
// head point (sx, sy): there, unless it would overlap a 社畜 label already
// drawn; then one step up above that label (labelDodges), and if it still
// overlaps one, slid sideways away from it by at most half a label. Two
// 社畜 standing close in a crowd would otherwise merge their names
// (「行銷」 and 「工程師」 read as 「行銷師」, the look review of M4); a label
// never moves more than a step and half a label from its 社畜, so a crowd
// of three does not pile its names high over the wrong heads. Labels are
// drawn far to near, so the nearer one moves.
func (h *HUD) clearOfLabels(sx, sy, k float64, fs *faceSet) (float64, float64) {
	w := heroBarW*k + 24*k // the bar, the level badge and a little air
	tall := heroBarH*k + k + ui.LineHeight(fs.name)
	hit := func(x, y float64) *nameBox {
		for i := range h.nameBoxes {
			if b := &h.nameBoxes[i]; x-w/2 < b.x1 && b.x0 < x+w/2 && y-tall < b.y1 && b.y0 < y {
				return b
			}
		}
		return nil
	}
	for range labelDodges {
		b := hit(sx, sy)
		if b == nil {
			return sx, sy
		}
		sy = b.y0 - k
	}
	if b := hit(sx, sy); b != nil {
		if cx := (b.x0 + b.x1) / 2; sx < cx {
			sx = max(sx-w/2, b.x0-w/2)
		} else {
			sx = min(sx+w/2, b.x1+w/2)
		}
	}
	return sx, sy
}

// unitH is how tall a kind of unit stands, in units.
func unitH(k world.BodyKind) float64 {
	switch k {
	case world.KindHero, world.KindDecoy: // the 董事長立牌 is as tall as a 社畜 (models)
		return heroH
	case world.KindDispatch, world.KindTemp:
		return minionH
	}
	if k == world.KindClock {
		return creatureH * view.ClockRise // scene3d draws the punch clock this much taller
	}
	return creatureH
}

// shieldOf is the shield 社畜 u carries, from the HUD model.
func shieldOf(f *view.Frame, u *view.Unit) int32 {
	if i := int(u.ID) - 1; i >= 0 && i < len(f.HUD.Shields) {
		return f.HUD.Shields[i]
	}
	return 0
}

// heroBar is a 社畜's head bar with (sx, sy) its bottom centre: health in
// the team colour (yours green in a gold frame) with ticks every 20%, its
// shield as a white segment after the health, the level badge (square for
// you and allies, a diamond for enemies) and the job name above.
func (h *HUD) heroBar(dst *ebiten.Image, u *view.Unit, shield int32, sx, sy float64, k int, fs *faceSet) {
	kk := float64(k)
	w, hh := heroBarW*kk, heroBarH*kk
	x, y := sx-math.Round(w/2), sy-hh
	team := min(int(u.Team), 2)
	fill, frame := colTeam[team], colFrame
	if u.Mine {
		fill, frame = colHP, colGold
	}
	shieldBar(dst, x, y, w, hh, kk, u.HP, u.MaxHP, shield, fill, frame)
	for t := 1; t < 5; t++ { // a thin tick every 20%
		rect(dst, x+math.Round(w*float64(t)/5), y, 1, hh, colTick)
	}
	h.levelBadge(dst, u, x-6*kk, y+hh/2, kk, fs)
	name, most := charName(u.Char), 60*kk
	if h.standIn(u) { // the mark stays on its head after the notice fades, the job name whole beside it
		name, most = StrStandInMark+name, most+ui.Width(fs.name, StrStandInMark)
	}
	col := colTeam[team]
	if u.Mine {
		col = colGold
	}
	ny := y - kk - ui.LineHeight(fs.name)
	tw := ui.Width(fs.name, name) // a dark pill, so the name reads over lit signs and other labels
	ui.Fill(dst, image.Rect(int(sx-tw/2-2*kk), int(ny), int(sx+tw/2+2*kk), int(ny+ui.LineHeight(fs.name))), colTag)
	h.text(dst, name, sx, ny, most, ui.Style{Face: fs.name, Color: col, Align: ui.AlignCenter, Shadow: true})
	nw := max(w, ui.Width(fs.name, name)) + 12*kk // the level badge on the left
	h.nameBoxes = append(h.nameBoxes, nameBox{sx - nw/2, ny, sx + nw/2, y + hh})
	if u.Mine {
		drawArrow(dst, sx, ny, kk)
	}
}

// standIn is whether a computer plays 社畜 u for its dropped person now:
// the screen marks that seat's name (SetSeats) while the picture says so.
func (h *HUD) standIn(u *view.Unit) bool {
	i := int(u.ID) - 1
	return i >= 0 && i < len(h.names) && strings.HasPrefix(h.names[i], StrStandInMark)
}

// levelBadge is the level number in a square (you and allies) or a
// diamond (enemies) centred on (cx, cy).
func (h *HUD) levelBadge(dst *ebiten.Image, u *view.Unit, cx, cy, k float64, fs *faceSet) {
	team := min(int(u.Team), 2)
	if u.Ally || u.Mine {
		edge := colTeam[team]
		if u.Mine {
			edge = colGold
		}
		rect(dst, cx-5*k, cy-5*k, 10*k, 10*k, edge)
		rect(dst, cx-4*k, cy-4*k, 8*k, 8*k, colFrame)
	} else {
		diamond(dst, cx, cy, 6.5*k, colTeam[team])
		diamond(dst, cx, cy, 5*k, colFrame)
	}
	lv := levelText(u.Level)
	h.text(dst, lv, cx, cy-6*k, 8*k, ui.Style{Face: fs.small, Color: ui.ColText, Align: ui.AlignCenter})
}

// levelText is a level as a badge shows it.
func levelText(l uint8) string {
	if l < uint8(len(digits)) {
		return digits[l]
	}
	return fmt.Sprint(l)
}

var digits = [...]string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}

// buildings draws the 「施工中」 plate over each locked building and a
// bar over each hurt one that still stands.
func (h *HUD) buildings(dst *ebiten.Image, f *view.Frame, p Projector, k float64) {
	w := h.theWorld()
	for i := range f.Bldg {
		b, wb := &f.Bldg[i], &w.Buildings[i]
		if !bldPlate(f, b) {
			continue
		}
		top := b.Top
		if top <= 0 {
			top = roofDefault[min(int(wb.Tier), 2)]
		}
		cx, cy := float64(wb.Box.X0+wb.Box.X1)/2/world.Sub, float64(wb.Box.Y0+wb.Box.Y1)/2/world.Sub
		sx, sy, ok := p.Project(cx, cy, top+bldAbove)
		if !ok {
			continue
		}
		sx, sy = math.Round(sx), math.Round(sy)
		if b.Locked {
			h.lockPlate(dst, sx, sy, int(k))
			continue
		}
		bw, bh := bldBarW*k, bldBarH*k
		bar(dst, sx-math.Round(bw/2), sy-bh, bw, bh, k, float64(b.HP), colTeam[min(int(wb.Team), 2)], colFrame)
	}
}

// bldPlate is whether building b shows a plate over it: the padlock while
// it is locked, or its bar once it has really taken damage. Before the
// fight no building can have been damaged (and a frame with no picture
// yet holds zero records, which read as empty bars), and a ruin shows
// nothing.
func bldPlate(f *view.Frame, b *view.BldShow) bool {
	switch {
	case b.Fallen():
		return false
	case b.Locked:
		return true
	}
	return f.Phase >= rules.PhaseFight && b.HP < 1
}

// lockPlate is the 「施工中」 plate, bottom centre at (sx, sy): a padlock
// and the words on a yellow-edged dark plate, the look of a site sign.
func (h *HUD) lockPlate(dst *ebiten.Image, sx, sy float64, k int) {
	fs := h.facesAt(k)
	kk := float64(k)
	tw := ui.Width(fs.name, StrBuilding)
	w, hh := tw+16*kk, 18*kk
	x, y := sx-math.Round(w/2), sy-hh
	rect(dst, x, y, w, hh, colNeutral)
	rect(dst, x+kk, y+kk, w-2*kk, hh-2*kk, colFrame)
	padlock(dst, x+3*kk, y+5*kk, kk, colNeutral)
	h.text(dst, StrBuilding, x+12*kk, y+kk, tw, ui.Style{Face: fs.name, Color: colNeutral})
}

// shieldBar is a health bar with a shield: when health and shield
// together pass the most health the bar stands for their sum, so the
// shield always shows whole, white, after the health.
func shieldBar(dst *ebiten.Image, x, y, w, hh, t float64, hp, maxHP, shield int32, fill, frame color.Color) {
	full := float64(max(maxHP, hp+max(shield, 0)))
	if full <= 0 {
		bar(dst, x, y, w, hh, t, 0, fill, frame)
		return
	}
	bar(dst, x, y, w, hh, t, float64(max(hp, 0))/full, fill, frame)
	if shield <= 0 {
		return
	}
	x0 := x + math.Round(w*float64(max(hp, 0))/full)
	sw := math.Max(math.Round(w*float64(shield)/full), t)
	rect(dst, x0, y, math.Min(sw, x+w-x0), hh, colShield)
}

// stamps draws the effects' 2D text (「畫大餅！」, 「查」, 「錄音中」) centred
// on their points, big or small as they ask, in their colour, fading.
func (h *HUD) stamps(dst *ebiten.Image, f *view.Frame, p Projector, k int, fs *faceSet) {
	for i := range f.Stamps {
		s := &f.Stamps[i]
		if s.Alpha <= 0 || s.Text == "" {
			continue
		}
		sx, sy, ok := p.Project(s.X, s.Y, s.H)
		if !ok {
			continue
		}
		face := fs.name
		switch {
		case s.Big:
			face = fs.title
		case s.Small:
			face = fs.small
		}
		c := fade(color.RGBA{s.Col.R, s.Col.G, s.Col.B, 0xff}, s.Alpha)
		lh := ui.LineHeight(face)
		y := sy - lh/2
		if !s.Small { // a shout: the names stay readable, the shout moves up …
			w := ui.Width(face, s.Text)
			y = h.clearOfNames(sx, y, w, lh)
			// Never under the top bar, where it would be cut off.
			y = max(y, (worldY0+2)*float64(k))
			h.nameBoxes = append(h.nameBoxes, nameBox{sx - w/2, y, sx + w/2, y + lh}) // … and the numbers keep off it
		}
		h.text(dst, s.Text, math.Round(sx), math.Round(y), 220*float64(k),
			ui.Style{Face: face, Color: c, Align: ui.AlignCenter, Shadow: !s.Small})
	}
}

// fade is c premultiplied to alpha a (0..1), as the text drawing wants.
func fade(c color.RGBA, a float32) color.RGBA {
	a = max(0, min(a, 1))
	return color.RGBA{uint8(float32(c.R) * a), uint8(float32(c.G) * a), uint8(float32(c.B) * a), uint8(255 * a)}
}

// numbers draws the floating damage and heal numbers, each centred on its
// point (moved up clear of any 社畜's name and bar, and of the numbers
// already drawn): white damage, green heals with a plus, and the grey 0
// of a hit on a locked building.
func (h *HUD) numbers(dst *ebiten.Image, f *view.Frame, p Projector, k int, fs *faceSet) {
	for i := range f.Numbers {
		n := &f.Numbers[i]
		if n.Alpha <= 0 {
			continue
		}
		sx, sy, ok := p.Project(n.X, n.Y, n.H)
		if !ok {
			continue
		}
		s, c := fmt.Sprint(n.N), ui.ColText
		switch {
		case n.Heal:
			s, c = "+"+s, colHeal
		case n.N == 0:
			c = colZero
		}
		c.A = uint8(255 * max(0, min(n.Alpha, 1)))
		c.R, c.G, c.B = uint8(int(c.R)*int(c.A)/255), uint8(int(c.G)*int(c.A)/255), uint8(int(c.B)*int(c.A)/255)
		lh := ui.LineHeight(fs.name)
		w := ui.Width(fs.name, s)
		y := h.clearOfNames(sx, sy-lh/2, w, lh) // a number never sits on a 社畜's name …
		// … nor on another number: numbers landing together on one spot
		// read as one long one (「10000」 for 100 and 00, the look review).
		h.nameBoxes = append(h.nameBoxes, nameBox{sx - w/2 - float64(k), y, sx + w/2 + float64(k), y + lh})
		h.text(dst, s, math.Round(sx), math.Round(y), 60*float64(k), ui.Style{Face: fs.name, Color: c, Align: ui.AlignCenter, Shadow: true})
	}
}

// mineFirst moves your own 社畜 to the front of the draw order (the rest
// keep theirs): its bar and name are placed first, so every other label,
// number and shout is kept clear of them and yours is never buried in a
// teamfight.
func mineFirst(order []drawn, us []view.Unit) {
	for i, d := range order {
		if us[d.i].Mine && us[d.i].Kind == world.KindHero {
			copy(order[1:i+1], order[:i])
			order[0] = d
			return
		}
	}
}
