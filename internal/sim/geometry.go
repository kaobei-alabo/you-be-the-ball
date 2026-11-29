package sim

import "math"

// Screen and court dimensions in logical pixels [spec 4.1].
const (
	// 768×432 art pixels [spec 16]: the court keeps pokesurvivor's
	// proportions (characters and court take the same share of the screen
	// as at 384×216) but with twice the pixel density, for Gather-Town-like
	// detail. Every length below is exactly 2× the 384×216 layout.
	ScreenW = 768
	ScreenH = 432

	hudH    = 28  // top HUD strip (deadline)
	rosterH = 80  // bottom roster strip (portrait + name + tag)
	bandW   = 32  // thickness of an outfield desk band = one 32 px tile
	courtX0 = 16  // outer-left edge of the court
	courtY0 = 32  // outer-top edge of the court
	courtX1 = 752 // outer-right edge of the court
	courtY1 = 348 // outer-bottom edge of the court
)

// Side identifies the left or right outfield.
type Side int

const (
	SideLeft Side = iota
	SideRight
)

// Other returns the opposite side.
func (s Side) Other() Side { return 1 - s }

// Rect is an axis-aligned rectangle; X,Y is the top-left corner.
type Rect struct{ X, Y, W, H float64 }

func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }
func (r Rect) Center() Vec     { return Vec{r.X + r.W/2, r.Y + r.H/2} }

// Contains reports whether p lies inside r (edges inclusive).
func (r Rect) Contains(p Vec) bool {
	return p.X >= r.X && p.X <= r.Right() && p.Y >= r.Y && p.Y <= r.Bottom()
}

// Clamp returns p moved inside r shrunk by margin on every edge.
func (r Rect) Clamp(p Vec, margin float64) Vec {
	return Vec{
		math.Max(r.X+margin, math.Min(r.Right()-margin, p.X)),
		math.Max(r.Y+margin, math.Min(r.Bottom()-margin, p.Y)),
	}
}

// Outfield is one ㄇ-shaped outfield [spec 4.2].
type Outfield struct {
	Side  Side
	Desks [3]Rect // top strip, end-line strip, bottom strip
	Path  Path    // walkable centre line, top tip → corner → corner → bottom tip
}

// Layout is the fixed geometry of the screen and court.
type Layout struct {
	HUD    Rect        // deadline strip
	Roster Rect        // character roster strip
	Inner  Rect        // employees' rectangle
	Out    [2]Outfield // indexed by Side
	Gaps   [2]Rect     // out-of-bounds openings: [0] top, [1] bottom
	Third  float64     // one third of the inner rectangle's width
}

// DefaultLayout builds the court described in spec 4.2: each sideline is
// split into thirds — left outfield, out-of-bounds gap, right outfield.
func DefaultLayout() Layout {
	inner := Rect{courtX0 + bandW, courtY0 + bandW, courtX1 - courtX0 - 2*bandW, courtY1 - courtY0 - 2*bandW}
	third := inner.W / 3
	topMid, botMid := courtY0+bandW/2.0, courtY1-bandW/2.0

	left := Outfield{
		Side: SideLeft,
		Desks: [3]Rect{
			{courtX0, courtY0, bandW + third, bandW},
			{courtX0, inner.Y, bandW, inner.H},
			{courtX0, inner.Bottom(), bandW + third, bandW},
		},
		Path: NewPath(
			[]Vec{{inner.X + third, topMid}, {courtX0 + bandW/2.0, topMid}, {courtX0 + bandW/2.0, botMid}, {inner.X + third, botMid}},
			[]Vec{{0, 1}, {1, 0}, {0, -1}},
			bandW/2.0,
		),
	}
	right := Outfield{
		Side: SideRight,
		Desks: [3]Rect{
			{inner.Right() - third, courtY0, bandW + third, bandW},
			{inner.Right(), inner.Y, bandW, inner.H},
			{inner.Right() - third, inner.Bottom(), bandW + third, bandW},
		},
		Path: NewPath(
			[]Vec{{inner.Right() - third, topMid}, {courtX1 - bandW/2.0, topMid}, {courtX1 - bandW/2.0, botMid}, {inner.Right() - third, botMid}},
			[]Vec{{0, 1}, {-1, 0}, {0, -1}},
			bandW/2.0,
		),
	}
	return Layout{
		HUD:    Rect{0, 0, ScreenW, hudH},
		Roster: Rect{0, ScreenH - rosterH, ScreenW, rosterH},
		Inner:  inner,
		Out:    [2]Outfield{left, right},
		Gaps: [2]Rect{
			{inner.X + third, courtY0, third, bandW},
			{inner.X + third, inner.Bottom(), third, bandW},
		},
		Third: third,
	}
}

// ClassifyExit decides where a launched body that leaves the inner rectangle
// at point p ends up [spec 5.3]. p should be on (or just past) the inner
// boundary. out is true when p is in a top/bottom out-of-bounds gap;
// otherwise side is the outfield it lands in (either side counts, Q4).
func (l Layout) ClassifyExit(p Vec) (side Side, out bool) {
	in := l.Inner
	switch {
	case p.X <= in.X:
		return SideLeft, false
	case p.X >= in.Right():
		return SideRight, false
	case p.X < in.X+l.Third:
		return SideLeft, false
	case p.X > in.Right()-l.Third:
		return SideRight, false
	default:
		return 0, true
	}
}
