package view

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// Props beside a unit (the owner's hard rule, as drawn): many effect
// pieces stand at body height a fixed offset beside the unit they belong
// to (專案經理's kanban board, 人資's office door, 工程師's monitor, the
// 已讀 bubble, 秘書's cup). A 社畜 may stand with its centre 12 px from a
// wall, so a prop 28 px to that side would be drawn 16 px inside the
// building, a solid thing standing in a wall. clearOf moves such a piece
// to the other side of its unit, or onto the unit itself, so nothing
// raised is ever drawn over closed ground.

// propFoot is the ground a raised prop covers, for the wall check: about
// the width of the board or door piece.
var propFoot = world.Foot{HW: 8 * world.Sub, HH: 8 * world.Sub}

// propH is the height from which a piece counts as a raised prop: lower
// pieces (decals, sparks at the feet) lie on the ground and may cross a
// kerb as every ground decal does.
const propH = 0.5

// clearOf is where part p is drawn beside its anchor (x, y): the anchor
// plus p.Off, unless p is a raised prop and that point is not free, then
// the anchor minus p.Off (the other side), else the anchor itself (free:
// a unit stands there).
func (s *fxState) clearOf(p *FxPart, x, y float64) (float64, float64) {
	ox, oy := float64(p.Off[0]), float64(p.Off[1])
	if ox == 0 && oy == 0 || s.walls == nil || p.H < propH || p.Mesh < nDecals && p.Mesh != MeshNone {
		return x + ox, y + oy
	}
	free := func(px, py float64) bool { return s.walls.Free(world.LayerWalk, propFoot, world.PX(px, py)) }
	switch {
	case free(x+ox, y+oy):
		return x + ox, y + oy
	case free(x-ox, y-oy):
		return x - ox, y - oy
	}
	return x, y
}
