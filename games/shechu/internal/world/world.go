package world

import "sync"

// World is the whole static map. It is built once by Get and never changed,
// so every goroutine may read it without locks.
type World struct {
	Masks      [2]Mask // by Layer
	Shapes     []Shape
	Buildings  [14]Building // fixed order = picture order: blue 上 營/分, 中 營/分, 下 營/分, 總; then red twins
	Obstacles  []Obstacle
	Lots       []Lot
	Props      []Prop
	Lanes      [3]Lane     // 0 上路, 1 中路, 2 下路
	Camps      [8]Camp     // fixed order, twins adjacent (blue, red)
	Respawn    [2]Pt       // (296,1144), (2264,296)
	WaveSlots  [2][3][3]Pt // the door spots where waves appear
	ClearSlots [2][3][3]Pt // the same formation at the clear line (where a wave becomes ordinary)
	Areas      []NamedArea
	Landmarks  []Landmark

	// ground is the Walk mask from the shapes alone, before building boxes
	// and obstacles close cells: Check uses it to prove that lane buildings
	// stand on block ground.
	ground Mask
}

var (
	once   sync.Once
	theMap *World
)

// Get is the map, built on the first call.
func Get() *World {
	once.Do(func() { theMap = build() })
	return theMap
}

// build assembles the World from its tables. The order matters: masks need
// the shapes, buildings, obstacles and lanes; camps and areas name shapes;
// lots need the masks; props need lots; landmarks need props.
func build() *World {
	w := &World{
		Shapes:    shapes(),
		Buildings: buildings(),
		Obstacles: obstacles(),
		Lanes:     lanes(),
		Respawn:   respawns,
	}
	w.raster()
	w.Camps = camps(w.Shapes)
	w.Areas = areas(w)
	w.WaveSlots = waveSlots(w)
	w.ClearSlots = clearSlots(w)
	w.Lots = lots(w)
	w.Props, w.Landmarks = props(w)
	return w
}

// HalfOf is the team whose half p is in: blue where y > x - 560 (px), the
// side of 宵夜街 toward the blue corner. A point on the line itself goes to
// blue south of the centre and to red north of it, so the rule is exactly
// point-symmetric (the 南 clock, on the line, is blue's as in map.md); the
// centre itself is TeamNeutral.
func (w *World) HalfOf(p Pt) Team {
	d := p.Y - (p.X - 560*Sub)
	switch {
	case d > 0:
		return TeamBlue
	case d < 0:
		return TeamRed
	case p.Y > WorldH*Sub/2:
		return TeamBlue
	case p.Y < WorldH*Sub/2:
		return TeamRed
	}
	return TeamNeutral
}

// ShapeAt is the index of the first shape holding p, or -1 on closed ground
// (the border, a block, a building box or an obstacle). The shape table is
// in painting order, so the first match is how the ground looks there.
func (w *World) ShapeAt(p Pt) int {
	if p.X < Border*Sub || p.Y < Border*Sub || p.X >= (WorldW-Border)*Sub || p.Y >= (WorldH-Border)*Sub {
		return -1
	}
	for i := range w.Buildings {
		if w.Buildings[i].Box.Contains(p) {
			return -1
		}
	}
	for i := range w.Obstacles {
		if w.Obstacles[i].holds(p) {
			return -1
		}
	}
	for i := range w.Shapes {
		if w.Shapes[i].Contains(p) {
			return i
		}
	}
	return -1
}
