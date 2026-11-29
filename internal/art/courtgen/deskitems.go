package courtgen

import "image"

// workstation is the main kit on a desk.
type workstation uint8

const (
	wsMonitor workstation = iota
	wsDual
	wsLaptop
)

// placed is an item sprite at a canvas position.
type placed struct {
	spr  sprite
	x, y int
}

// deskSurface is the free top surface of d: inside its outline and above
// its front face.
func deskSurface(d Desk, t Tile) image.Rectangle {
	s := d.Rect.Inset(1)
	if t.Face {
		s.Max.Y = d.Rect.Max.Y - faceH
	}
	return s
}

// pickWorkstation chooses the desk's main kit; dual monitors need room.
func pickWorkstation(d Desk, room int) workstation {
	h := noise(d.Index, 0, 31)
	switch {
	case h < 0.25 && room >= 46:
		return wsDual
	case h > 0.72:
		return wsLaptop
	}
	return wsMonitor
}

func pickSmall(d Desk, slot int) sprite {
	return smallItems[int(noise(d.Index, slot, 32)*float64(len(smallItems)))]
}

func pickScreen(d Desk, n int) int { return int(noise(d.Index, n, 33) * screenKinds) }

func pickKeys(d Desk) Ramp {
	if noise(d.Index, 0, 34) < 0.5 {
		return kbDark
	}
	return kbWhite
}

func pickBezel(d Desk) Ramp {
	if noise(d.Index, 0, 35) < 0.25 {
		return bezelWhite
	}
	return bezelDark
}

// paintDeskItems dresses one desk according to where its sitter is.
func (c *canvas) paintDeskItems(d Desk, t Tile) {
	s := deskSurface(d, t)
	var items []placed
	switch {
	case d.Corner:
		items = cornerKit(d, s)
	case d.Seat == SeatS:
		items = frontKit(d, s)
	case d.Seat == SeatN:
		items = backKit(d, s)
	default:
		items = sideKit(d, s)
	}
	for _, it := range items {
		c.blit(it.spr, it.x, it.y, true)
	}
}

func cornerKit(d Desk, s image.Rectangle) []placed {
	spr := cornerItems[int(noise(d.Index, 0, 36)*float64(len(cornerItems)))]
	b := spr.Bounds()
	return []placed{{spr, s.Min.X + (s.Dx()-b.Dx())/2, s.Max.Y - b.Dy()}}
}

// row lays sprites left to right, bottom-aligned at bottom, centred as a
// group in s with a hash jitter, and fills the space left on either side
// with small things. It also returns where the main group starts and how
// wide it is.
func row(d Desk, s image.Rectangle, bottom int, main []sprite) (out []placed, x0, span int) {
	for _, m := range main {
		span += m.Bounds().Dx() - 1
	}
	jitter := int(noise(d.Index, 0, 37)*7) - 3
	x0 = s.Min.X + (s.Dx()-span)/2 + jitter
	x0 = max(s.Min.X, min(x0, s.Max.X-span))
	x := x0
	for _, m := range main {
		out = append(out, placed{m, x, bottom - m.Bounds().Dy()})
		x += m.Bounds().Dx() - 1
	}
	left := image.Rect(s.Min.X, s.Min.Y, x0, bottom)
	right := image.Rect(x+1, s.Min.Y, s.Max.X, bottom)
	out = append(fillSide(d, left, bottom, 1, true), out...)
	return append(out, fillSide(d, right, bottom, 2, false)...), x0, span
}

// fillSide puts up to two small items into r, hugging the main kit.
func fillSide(d Desk, r image.Rectangle, bottom, slot int, alignRight bool) []placed {
	var out []placed
	for k := 0; k < 2; k++ {
		spr := pickSmall(d, slot*4+k)
		w := spr.Bounds().Dx()
		if w > r.Dx() || spr.Bounds().Dy() > bottom-r.Min.Y {
			continue
		}
		x := r.Min.X
		if alignRight {
			x = r.Max.X - w
			r.Max.X -= w - 1
		} else {
			r.Min.X += w - 1
		}
		lift := int(noise(d.Index, slot*4+k, 38) * 3)
		out = append(out, placed{spr, x, bottom - spr.Bounds().Dy() - lift})
	}
	return out
}

// frontKit: the sitter is south of the desk, so screens face the viewer,
// with the keyboard and mouse in front of them.
func frontKit(d Desk, s image.Rectangle) []placed {
	var main []sprite
	switch pickWorkstation(d, s.Dx()) {
	case wsDual:
		main = []sprite{monitorFront(pickScreen(d, 0), pickBezel(d)), monitorFront(pickScreen(d, 1), pickBezel(d))}
	case wsLaptop:
		return firstOf(row(d, s, s.Max.Y, []sprite{laptopFront(pickScreen(d, 0))}))
	default:
		main = []sprite{monitorFront(pickScreen(d, 0), pickBezel(d))}
	}
	out, x0, span := row(d, s, s.Max.Y, main)
	keys := pickKeys(d)
	kb, ms := keyboard(keys, false), mouse(keys)
	kx := x0 + (span-kb.Bounds().Dx())/2
	ky := s.Max.Y - kb.Bounds().Dy()
	return append(out, placed{kb, kx, ky}, placed{ms, kx + kb.Bounds().Dx() - 1, ky + 1})
}

func firstOf(p []placed, _, _ int) []placed { return p }

// backKit: the sitter is north of the desk, so the viewer sees the backs
// of the screens (the keyboard is hidden behind them).
func backKit(d Desk, s image.Rectangle) []placed {
	var main []sprite
	shell := backShells[int(noise(d.Index, 0, 40)*float64(len(backShells)))]
	switch pickWorkstation(d, s.Dx()) {
	case wsDual:
		main = []sprite{monitorBack(shell), monitorBack(shell)}
	case wsLaptop:
		main = []sprite{laptopBack()}
	default:
		main = []sprite{monitorBack(shell)}
	}
	return firstOf(row(d, s, s.Max.Y, main))
}

// sideKit: the sitter is beside the desk on the outer side (west for the
// left band, east for the right). Screens stand on the court side facing
// the sitter, the keyboard lies between, small things fill both ends. The
// kit is laid out for a west sitter and mirrored for an east one.
func sideKit(d Desk, s image.Rectangle) []placed {
	cy := (s.Min.Y + s.Max.Y) / 2
	var kit []placed
	if pickWorkstation(d, 0) == wsLaptop {
		lp := laptopSide(pickScreen(d, 0))
		b := lp.Bounds()
		kit = append(kit, placed{lp, s.Max.X - b.Dx(), cy - b.Dy()/2})
	} else {
		keys := pickKeys(d)
		mon, kb, ms := monitorSide(pickScreen(d, 0), pickBezel(d)), keyboard(keys, true), mouse(keys)
		mx := s.Max.X - mon.Bounds().Dx()
		kx := mx - kb.Bounds().Dx()
		ky := cy - kb.Bounds().Dy()/2
		kit = append(kit, placed{mon, mx, cy - mon.Bounds().Dy()/2 - 2},
			placed{kb, kx, ky}, placed{ms, kx + 1, ky + kb.Bounds().Dy() - 1})
	}
	fixed := len(kit)
	top, bot := cy, cy
	for _, p := range kit {
		top = min(top, p.y)
		bot = max(bot, p.y+p.spr.Bounds().Dy())
	}
	kit = append(kit, endItem(d, image.Rect(s.Min.X, s.Min.Y, s.Max.X, top), 1)...)
	kit = append(kit, endItem(d, image.Rect(s.Min.X, bot, s.Max.X, s.Max.Y), 2)...)
	if d.Seat == SeatE {
		kit = mirrorKit(kit, s, fixed)
	}
	return kit
}

// endItem puts up to two small things side by side in r (an end of a
// side desk), as far as they fit.
func endItem(d Desk, r image.Rectangle, slot int) []placed {
	var out []placed
	x := r.Min.X + 1
	for k := 0; k < 2; k++ {
		spr := pickSmall(d, slot*3+k)
		b := spr.Bounds()
		if x+b.Dx() > r.Max.X || b.Dy() > r.Dy() {
			continue
		}
		y := r.Min.Y + int(noise(d.Index, slot*3+k, 39)*float64(r.Dy()-b.Dy()+1))
		out = append(out, placed{spr, x, y})
		x += b.Dx() + 1
	}
	return out
}

// mirrorKit reflects a west-sitter kit across s for an east sitter. The
// first flipped items (the workstation) are mirrored; small things keep
// their lighting.
func mirrorKit(kit []placed, s image.Rectangle, flipped int) []placed {
	out := make([]placed, len(kit))
	for i, p := range kit {
		w := p.spr.Bounds().Dx()
		spr := p.spr
		if i < flipped {
			spr = flipH(spr)
		}
		out[i] = placed{spr, s.Min.X + s.Max.X - p.x - w, p.y}
	}
	return out
}
