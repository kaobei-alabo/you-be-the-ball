package world

import "math"

// The map's size and the units every other package converts through.
// Ground positions are fixed point (1/16 px) so that mirror symmetry is
// exact and no position depends on how a machine rounds floats.
const (
	Sub         = 16   // fixed point: 1/16 px
	WorldW      = 2560 // px
	WorldH      = 1440 // px
	Border      = 96   // px, always solid
	PxPerUnit   = 32   // 3D: X = px/32 - 40, Z = py/32 - 22.5, Y up
	MaskCell    = 4    // px
	MaskW       = WorldW / MaskCell
	MaskH       = WorldH / MaskCell
	ClearHeight = 2.4 // units: drawn over walkable ground only above this
)

// Pt is a ground point in 1/16 px.
type Pt struct{ X, Y int32 }

// Box is a half-open rectangle [X0, X1) x [Y0, Y1) in 1/16 px.
type Box struct{ X0, Y0, X1, Y1 int32 }

// Team is a side of the match. Neutral is for creatures and the map itself.
type Team uint8

const (
	TeamBlue Team = iota
	TeamRed
	TeamNeutral
)

// PX converts map pixels to a Pt, rounding half away from zero so that a
// point and its mirror round the same way.
func PX(x, y float64) Pt {
	return Pt{int32(math.Round(x * Sub)), int32(math.Round(y * Sub))}
}

// PxF is p in map pixels.
func (p Pt) PxF() (x, y float64) { return float64(p.X) / Sub, float64(p.Y) / Sub }

// Add is p + q.
func (p Pt) Add(q Pt) Pt { return Pt{p.X + q.X, p.Y + q.Y} }

// Sub is p - q.
func (p Pt) Sub(q Pt) Pt { return Pt{p.X - q.X, p.Y - q.Y} }

// Mirror is p turned half a turn about the map's centre, (2560-x, 1440-y):
// the red half is the blue half mirrored this way.
func (p Pt) Mirror() Pt { return Pt{WorldW*Sub - p.X, WorldH*Sub - p.Y} }

// Mirror is b turned half a turn about the map's centre. Because b is
// half-open, its mirrored edges swap ends.
func (b Box) Mirror() Box {
	return Box{WorldW*Sub - b.X1, WorldH*Sub - b.Y1, WorldW*Sub - b.X0, WorldH*Sub - b.Y0}
}

// Contains is whether p lies in b (half-open).
func (b Box) Contains(p Pt) bool {
	return p.X >= b.X0 && p.X < b.X1 && p.Y >= b.Y0 && p.Y < b.Y1
}

// Grow is b made larger by a foot's half sizes on every side: a centre
// inside Grow(f) is a foot that overlaps b.
func (b Box) Grow(f Foot) Box { return Box{b.X0 - f.HW, b.Y0 - f.HH, b.X1 + f.HW, b.Y1 + f.HH} }

// DistPx is the distance between a and b in map pixels.
func DistPx(a, b Pt) float64 {
	dx, dy := float64(a.X-b.X)/Sub, float64(a.Y-b.Y)/Sub
	return math.Hypot(dx, dy)
}

// DistToBoxPx is how far p is from b's edge in pixels, 0 inside. Reach and
// range to a building are measured this way.
func DistToBoxPx(p Pt, b Box) float64 {
	dx := max(b.X0-p.X, 0, p.X-(b.X1-1))
	dy := max(b.Y0-p.Y, 0, p.Y-(b.Y1-1))
	return math.Hypot(float64(dx)/Sub, float64(dy)/Sub)
}

// ToUnits is p in 3D units on the ground plane (Y up, the map centred on
// the origin).
func ToUnits(p Pt) (x, z float64) {
	px, py := p.PxF()
	return px/PxPerUnit - WorldW/2/PxPerUnit, py/PxPerUnit - float64(WorldH)/2/PxPerUnit
}

// FromUnits is the ground point under 3D position (x, z).
func FromUnits(x, z float64) Pt {
	return PX((x+WorldW/2/PxPerUnit)*PxPerUnit, (z+float64(WorldH)/2/PxPerUnit)*PxPerUnit)
}
