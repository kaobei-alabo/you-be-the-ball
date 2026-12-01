package sim

import "math"

// Vec is a 2D point or direction in world (logical pixel) space.
type Vec struct{ X, Y float64 }

func (a Vec) Add(b Vec) Vec       { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec       { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Scale(k float64) Vec { return Vec{a.X * k, a.Y * k} }
func (a Vec) Dot(b Vec) float64   { return a.X*b.X + a.Y*b.Y }
func (a Vec) Len() float64        { return math.Hypot(a.X, a.Y) }
func (a Vec) Dist(b Vec) float64  { return a.Sub(b).Len() }

// Norm returns a unit vector, or the zero vector for a zero input.
func (a Vec) Norm() Vec {
	l := a.Len()
	if l == 0 {
		return Vec{}
	}
	return a.Scale(1 / l)
}

// Dir8 is one of the eight compass directions a character can face.
// Screen coordinates: +Y points down.
type Dir8 int

const (
	DirDown Dir8 = iota
	DirDownRight
	DirRight
	DirUpRight
	DirUp
	DirUpLeft
	DirLeft
	DirDownLeft
)

var dir8Vecs = [8]Vec{
	{0, 1}, {math.Sqrt2 / 2, math.Sqrt2 / 2}, {1, 0}, {math.Sqrt2 / 2, -math.Sqrt2 / 2},
	{0, -1}, {-math.Sqrt2 / 2, -math.Sqrt2 / 2}, {-1, 0}, {-math.Sqrt2 / 2, math.Sqrt2 / 2},
}

// Vec returns the unit vector for d.
func (d Dir8) Vec() Vec { return dir8Vecs[((d%8)+8)%8] }

// DirFromInput maps held arrow keys to a direction. ok is false when no
// direction is held (or opposite keys cancel out).
func DirFromInput(in Input) (d Dir8, ok bool) {
	dx, dy := 0, 0
	if in.Left {
		dx--
	}
	if in.Right {
		dx++
	}
	if in.Up {
		dy--
	}
	if in.Down {
		dy++
	}
	switch {
	case dx == 0 && dy == 0:
		return 0, false
	case dx == 0 && dy > 0:
		return DirDown, true
	case dx > 0 && dy > 0:
		return DirDownRight, true
	case dx > 0 && dy == 0:
		return DirRight, true
	case dx > 0 && dy < 0:
		return DirUpRight, true
	case dx == 0 && dy < 0:
		return DirUp, true
	case dx < 0 && dy < 0:
		return DirUpLeft, true
	case dx < 0 && dy == 0:
		return DirLeft, true
	default:
		return DirDownLeft, true
	}
}
