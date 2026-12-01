package courtgen

import "image"

var (
	chairMetal = Ramp{rgb(0xc9ccd8), rgb(0x9b9fb0), rgb(0x6c7084), outlineCol}
	// chairRamps are the office-chair upholstery colours.
	chairRamps = []Ramp{
		{rgb(0x6c7189), rgb(0x4c5068), rgb(0x3a3d53), outlineCol}, // charcoal
		{rgb(0x6f86c2), rgb(0x4c63a0), rgb(0x3a4c80), outlineCol}, // blue
		{rgb(0x5f9fa6), rgb(0x407e86), rgb(0x30636b), outlineCol}, // teal
	}
)

// chairBack is an office chair seen from behind (bottom band: the sitter
// faces north, toward the desk).
func chairBack(u Ramp) sprite {
	p := newPen(16, 15)
	p.round(1, 0, 14, 10, u.Mid)
	p.rect(3, 1, 10, 1, u.Light)
	p.rect(2, 2, 1, 6, u.Light)
	p.rect(4, 5, 8, 1, u.Dark) // stitch line
	p.rect(2, 9, 12, 1, u.Dark)
	p.rect(0, 6, 2, 5, u.Dark)
	p.rect(14, 6, 2, 5, u.Dark)
	p.rect(0, 6, 2, 1, u.Light)
	p.rect(14, 6, 2, 1, u.Light)
	p.rect(2, 10, 12, 2, u.Mid)
	p.rect(2, 11, 12, 1, u.Dark)
	p.rect(7, 12, 2, 1, chairMetal.Dark)
	p.rect(3, 13, 10, 1, chairMetal.Mid)
	p.px(3, 14, outlineCol)
	p.px(8, 14, outlineCol)
	p.px(12, 14, outlineCol)
	return p.finish()
}

// chairFront is an office chair seen from the front, tucked behind a desk
// (top band: the sitter faces south, toward the desk); the desk hides its
// lower half.
func chairFront(u Ramp) sprite {
	p := newPen(16, 14)
	p.round(1, 0, 14, 9, u.Mid)
	p.round(3, 1, 10, 6, u.Light)
	p.rect(4, 2, 8, 1, mix(u.Light, rgb(0xffffff), 0.3))
	p.rect(0, 5, 2, 6, u.Dark)
	p.rect(14, 5, 2, 6, u.Dark)
	p.rect(1, 9, 14, 4, u.Light)
	p.rect(1, 12, 14, 1, u.Dark)
	return p.finish()
}

// chairSide is an office chair in profile facing east (left end-line band:
// the sitter faces the desk on the court side).
func chairSide(u Ramp) sprite {
	p := newPen(13, 16)
	p.round(0, 0, 4, 11, u.Mid)
	p.rect(1, 1, 1, 8, u.Light)
	p.rect(3, 1, 1, 9, u.Dark)
	p.rect(2, 8, 11, 3, u.Mid)
	p.rect(4, 8, 9, 1, u.Light)
	p.rect(2, 10, 11, 1, u.Dark)
	p.rect(4, 5, 6, 1, u.Dark) // armrest
	p.rect(8, 6, 1, 2, u.Dark)
	p.rect(6, 11, 2, 3, chairMetal.Dark)
	p.rect(1, 14, 11, 1, chairMetal.Mid)
	p.px(1, 15, outlineCol)
	p.px(11, 15, outlineCol)
	return p.finish()
}

// chairSprites holds every chair pose in every upholstery, built once.
var chairSprites = func() map[Seat][]sprite {
	m := map[Seat][]sprite{}
	for _, u := range chairRamps {
		m[SeatS] = append(m[SeatS], chairBack(u))
		m[SeatN] = append(m[SeatN], chairFront(u))
		side := chairSide(u)
		m[SeatW] = append(m[SeatW], side)
		m[SeatE] = append(m[SeatE], flipH(side))
	}
	return m
}()

// paintChair puts d's chair on the side of the desk facing away from the
// court, inside the desk band. Chairs behind a desk are hidden by it.
func (c *canvas) paintChair(d Desk) {
	opts := chairSprites[d.Seat]
	pick := 0
	if noise(d.Index, 0, 11) > 0.6 {
		pick = 1 + int(noise(d.Index, 1, 11)*float64(len(opts)-1))
	}
	s := opts[min(pick, len(opts)-1)]
	at := chairPos(d, s.Bounds())
	if d.Seat == SeatS {
		c.blit(s, at.X, at.Y, true)
		return
	}
	c.blitBehindDesks(s, at.X, at.Y)
}

// chairPos centres the chair along its desk, against the band's outer edge.
func chairPos(d Desk, b image.Rectangle) image.Point {
	r, band := d.Rect, d.Band
	cx := (r.Min.X+r.Max.X)/2 - b.Dx()/2
	cy := (r.Min.Y+r.Max.Y)/2 - b.Dy()/2
	switch d.Seat {
	case SeatN:
		return image.Pt(cx, band.Min.Y)
	case SeatS:
		return image.Pt(cx, band.Max.Y-b.Dy())
	case SeatW:
		return image.Pt(band.Min.X, cy)
	}
	return image.Pt(band.Max.X-b.Dx(), cy)
}
