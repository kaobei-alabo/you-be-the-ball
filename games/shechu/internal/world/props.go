package world

import "math"

// PropClass is the rule a prop obeys against walkable ground; every class
// has a test (architecture 3.5, 3.7).
type PropClass uint8

const (
	PropOnSolid  PropClass = iota // stands wholly on closed ground (lamps, trees, stalls set into the kerb)
	PropOverhead                  // every part ≥ ClearHeight over walkable ground; posts are separate props
	PropFlat                      // decals, light pools: ≤ 0.05 units
	PropObstacle                  // stands on open ground and blocks: must name an Obstacle (none in v1)
)

// PropKind is what a prop is (a lamp, a tree, an arch …); worldgen decides
// how each kind looks.
type PropKind uint16

// The kinds of prop. Each has one class, noted after it.
const (
	PropKindLamp          PropKind = iota // OnSolid: a street lamp; Lane says its head colour
	PropKindLightPool                     // Flat: the light on the ground under a lamp or shop
	PropKindSign                          // OnSolid: a green two-way road sign; Text has both lines
	PropKindStall                         // OnSolid: a 宵夜街 food stall set into the block edge
	PropKindLanternPost                   // OnSolid: a post holding a lantern string
	PropKindLanterns                      // Overhead: a lantern string across 宵夜街
	PropKindArchPost                      // OnSolid: a post of a 宵夜街 arch
	PropKindArch                          // Overhead: 「宵夜街 北口／南口」 over the street
	PropKindGantryPost                    // OnSolid: a post of the 巨無霸雞排 gantry
	PropKindNeonSign                      // Overhead: 「巨無霸雞排」 hung over 宵夜圓環
	PropKindTree                          // OnSolid
	PropKindBin                           // OnSolid: beside an alley mouth, never in it
	PropKindShopFront                     // OnSolid: a landmark's shop front (Variant tells which)
	PropKindScooter                       // OnSolid: a parked scooter of 機車海
	PropKindQueuer                        // OnSolid: one of 手搖飲排隊人龍
	PropKindBays                          // Flat: painted parking bays or a queue line
	PropKindStairs                        // OnSolid: the 捷運 exit stairs, or the studio's back door
	PropKindCanopyPost                    // OnSolid
	PropKindCanopy                        // Overhead: at a landmark, over its pavement and the walkable ground before it, above ClearHeight
	PropKindBillboardPost                 // OnSolid
	PropKindBillboard                     // Overhead: the giant LED billboard
	PropKindBusStop                       // OnSolid: a bus shelter on the pavement behind a curb
)

// Prop is one placed prop. world owns every footprint and position; the art
// only decides looks and heights.
type Prop struct {
	ID       uint16
	Kind     PropKind
	Variant  uint8
	Class    PropClass
	At       Pt
	Yaw      float32  // the way its front faces, radians: 0 east (+x), π/2 south (+y)
	Foot     Box      // ground footprint
	Posts    []uint16 // prop IDs, overheads
	Obstacle int16    // -1 unless PropObstacle
	Text     string   // signs
	Lane     int8
	Half     Team
}

// placer places props one at a time. A prop that would stand on solid
// ground is placed only where its whole foot is on closed cells, off every
// building box and off every other such prop; when a spot fails it is
// nudged along the kerb a few times, then dropped. That keeps the class
// rule true by construction; Check proves it again.
type placer struct {
	w     *World
	props []Prop
}

// solidOK is whether a solid prop may stand on foot b.
func (pl *placer) solidOK(b Box) bool {
	if b.X1 <= b.X0 || b.Y1 <= b.Y0 || touchesOpen(&pl.w.Masks[LayerWalk], b) {
		return false
	}
	for i := range pl.w.Buildings {
		if overlaps(b, pl.w.Buildings[i].Box) {
			return false
		}
	}
	for i := range pl.props {
		if p := &pl.props[i]; p.Class == PropOnSolid && overlaps(b, p.Foot) {
			return false
		}
	}
	return true
}

// add appends a prop and gives it its ID, half and obstacle field.
func (pl *placer) add(p Prop) uint16 {
	p.ID = uint16(len(pl.props))
	p.Half = pl.w.HalfOf(p.At)
	p.Obstacle = -1
	pl.props = append(pl.props, p)
	return p.ID
}

// solid places a PropOnSolid of half size (hw, hh) px at at, or nudged
// along (nx, ny) px steps; ok is false if no spot was free.
func (pl *placer) solid(p Prop, hw, hh, nx, ny float64) (uint16, bool) {
	x, y := p.At.PxF()
	tries := 2 * placeTries
	if nx == 0 && ny == 0 {
		tries = 0
	}
	for k := 0; k <= tries; k++ {
		s := float64((k+1)/2) * placeNudge
		if k%2 == 0 {
			s = -s
		}
		cx, cy := x+nx*s, y+ny*s
		b := Box{PX(cx-hw, 0).X, PX(0, cy-hh).Y, PX(cx+hw, 0).X, PX(0, cy+hh).Y}
		if pl.solidOK(b) {
			p.At, p.Foot, p.Class = PX(cx, cy), b, PropOnSolid
			return pl.add(p), true
		}
	}
	return 0, false
}

// flat places a PropFlat of half size (hw, hh) px at p.At.
func (pl *placer) flat(p Prop, hw, hh float64) uint16 {
	x, y := p.At.PxF()
	p.Class, p.Foot = PropFlat, Box{PX(x-hw, 0).X, PX(0, y-hh).Y, PX(x+hw, 0).X, PX(0, y+hh).Y}
	return pl.add(p)
}

// overhead places a PropOverhead spanning its posts (and extra, a box in
// px it must also cover), if every post was placed.
func (pl *placer) overhead(p Prop, posts []uint16, extra Box) {
	b := extra
	for _, id := range posts {
		f := pl.props[id].Foot
		if b.X1 <= b.X0 {
			b = f
			continue
		}
		b = Box{min(b.X0, f.X0), min(b.Y0, f.Y0), max(b.X1, f.X1), max(b.Y1, f.Y1)}
	}
	p.Class, p.Foot, p.Posts = PropOverhead, b, posts
	x0, y0 := Pt{b.X0, b.Y0}.PxF()
	x1, y1 := Pt{b.X1, b.Y1}.PxF()
	if p.At == (Pt{}) {
		p.At = PX((x0+x1)/2, (y0+y1)/2)
	}
	pl.add(p)
}

// props places every prop of the map, landmarks first so that their spots
// are theirs, and returns the props and the landmark records.
func props(w *World) ([]Prop, []Landmark) {
	pl := &placer{w: w}
	lms := pl.landmarks()
	pl.market()
	pl.arches()
	pl.laneProps()
	pl.plazaTrees()
	pl.alleyBins()
	pl.streetLife()
	return pl.props, lms
}

// yawOf is the yaw of direction (dx, dy).
func yawOf(dx, dy float64) float32 { return float32(math.Atan2(dy, dx)) }

func overlaps(a, b Box) bool { return a.X0 < b.X1 && b.X0 < a.X1 && a.Y0 < b.Y1 && b.Y0 < a.Y1 }

// touchesOpen is whether any open cell of m overlaps b.
func touchesOpen(m *Mask, b Box) bool {
	i0, j0, i1, j1 := CellsOf(b)
	for j := j0; j < j1; j++ {
		for i := i0; i < i1; i++ {
			if m.Open(i, j) {
				return true
			}
		}
	}
	return false
}
