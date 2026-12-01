package courtgen

import (
	"image"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

const (
	deskDepth = 24 // desk counter depth across a 32 px band; chairs use the rest
	faceH     = 6  // rows of front face below a desk's south edge
	runDeskH  = 56 // target desk length along a top/bottom run
	runDeskV  = 50 // target desk length along an end-line run
)

// Seat says on which side of a desk its chair stands: always the side
// facing away from the court [spec 16.3].
type Seat uint8

const (
	SeatN Seat = iota // top band: chair north of the desk
	SeatS             // bottom band: chair south of the desk
	SeatW             // left end-line band
	SeatE             // right end-line band
)

// Desk is one desk of an outfield counter. Corner desks join the end-line
// run to a sideline run and carry no chair.
type Desk struct {
	Rect   image.Rectangle
	Band   image.Rectangle // the sim desk band it lies in
	Seat   Seat
	Corner bool
	Index  int // position in DeskLayout, for deterministic variety
}

// DeskLayout splits each outfield's ㄇ into desks: a counter deskDepth deep
// along the court side of every band, joined by a square corner desk, so
// the chairs fit in the outer part of the band.
func DeskLayout(l sim.Layout) []Desk {
	var out []Desk
	for _, o := range l.Out {
		top, end, bot := irect(o.Desks[0]), irect(o.Desks[1]), irect(o.Desks[2])
		sx0, sx1, seat := end.Max.X-deskDepth, end.Max.X, SeatW
		hx0, hx1 := end.Max.X, top.Max.X // sideline runs, court side of the corner
		if o.Side == sim.SideRight {
			sx0, sx1, seat = end.Min.X, end.Min.X+deskDepth, SeatE
			hx0, hx1 = top.Min.X, end.Min.X
		}
		tRun := image.Rect(hx0, top.Max.Y-deskDepth, hx1, top.Max.Y)
		bRun := image.Rect(hx0, bot.Min.Y, hx1, bot.Min.Y+deskDepth)
		out = append(out,
			Desk{Rect: image.Rect(sx0, tRun.Min.Y, sx1, tRun.Max.Y), Band: top, Seat: SeatN, Corner: true},
			Desk{Rect: image.Rect(sx0, bRun.Min.Y, sx1, bRun.Max.Y), Band: bot, Seat: SeatS, Corner: true})
		out = append(out, splitRun(tRun, top, SeatN, runDeskH)...)
		out = append(out, splitRun(image.Rect(sx0, end.Min.Y, sx1, end.Max.Y), end, seat, runDeskV)...)
		out = append(out, splitRun(bRun, bot, SeatS, runDeskH)...)
	}
	for i := range out {
		out[i].Index = i
	}
	return out
}

// splitRun cuts a counter into desks of roughly target length.
func splitRun(r, band image.Rectangle, seat Seat, target int) []Desk {
	vertical := seat == SeatW || seat == SeatE
	length := r.Dx()
	if vertical {
		length = r.Dy()
	}
	n := max(1, int(math.Round(float64(length)/float64(target))))
	desks := make([]Desk, 0, n)
	for i := 0; i < n; i++ {
		a, b := length*i/n, length*(i+1)/n
		d := image.Rect(r.Min.X+a, r.Min.Y, r.Min.X+b, r.Max.Y)
		if vertical {
			d = image.Rect(r.Min.X, r.Min.Y+a, r.Max.X, r.Min.Y+b)
		}
		desks = append(desks, Desk{Rect: d, Band: band, Seat: seat})
	}
	return desks
}

// DeskNeighbours is the autotile neighbour set of desk i: which of its 8
// neighbouring positions are covered by another desk. Orthogonal neighbours
// must share an edge; diagonal ones only need to touch the corner pixel.
func DeskNeighbours(desks []Desk, i int) Nb {
	r := desks[i].Rect
	var n Nb
	for j, d := range desks {
		if j == i {
			continue
		}
		o := d.Rect
		xOver := o.Min.X < r.Max.X && o.Max.X > r.Min.X
		yOver := o.Min.Y < r.Max.Y && o.Max.Y > r.Min.Y
		switch {
		case xOver && o.Max.Y == r.Min.Y:
			n |= NbN
		case xOver && o.Min.Y == r.Max.Y:
			n |= NbS
		case yOver && o.Max.X == r.Min.X:
			n |= NbW
		case yOver && o.Min.X == r.Max.X:
			n |= NbE
		}
		for _, c := range []struct {
			p   image.Point
			bit Nb
		}{
			{image.Pt(r.Min.X-1, r.Min.Y-1), NbNW}, {image.Pt(r.Max.X, r.Min.Y-1), NbNE},
			{image.Pt(r.Min.X-1, r.Max.Y), NbSW}, {image.Pt(r.Max.X, r.Max.Y), NbSE},
		} {
			if c.p.In(o) {
				n |= c.bit
			}
		}
	}
	return n
}

// paintDesks draws every desk with autotiled edges, then the soft shadows
// they cast, then the chairs (tucked behind or standing in front) and the
// items on each desk.
func (c *canvas) paintDesks(desks []Desk) {
	tiles := make([]Tile, len(desks))
	for i, d := range desks {
		n := DeskNeighbours(desks, i)
		tiles[i] = Autotile(n)
		c.paintDesk(d, tiles[i], n)
	}
	c.paintDeskShadows()
	for _, d := range desks {
		if !d.Corner && d.Seat != SeatS {
			c.paintChair(d)
		}
	}
	for i, d := range desks {
		c.paintDeskItems(d, tiles[i])
	}
	for _, d := range desks {
		if !d.Corner && d.Seat == SeatS {
			c.paintChair(d)
		}
	}
}

// paintDeskShadows darkens what lies up to 3 px south and 2 px east of a
// desk, fading with distance (light comes from the top-left).
func (c *canvas) paintDeskShadows() {
	b := c.img.Bounds()
	strength := [...]float64{0, 0.30, 0.18, 0.08}
	type mark struct {
		x, y int
		a    float64
	}
	var marks []mark
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c.isDesk(x, y) {
				continue
			}
			a := 0.0
			for k := 1; k <= 3; k++ {
				if c.isDesk(x, y-k) || (k <= 2 && c.isDesk(x-k, y-k+1)) {
					a = math.Max(a, strength[k])
				}
			}
			if a > 0 {
				marks = append(marks, mark{x, y, a})
			}
		}
	}
	for _, m := range marks {
		c.darken(m.x, m.y, m.a)
	}
}
