package view

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The range outline of an enemy building (map.md section 10): when you
// come within its range plus OutlineNearPx of a standing enemy building,
// its range is drawn on the ground as a thin dashed line in its team's
// colour, the box grown by its range with rounded corners. It warns of a
// tower still mostly off screen above or below you (the view shows only
// 168 px each way), and shows that 南區分公司 covers part of 中路 from
// behind a block. It is a flat decal in the ground batch (no draw of its
// own), 0.05 units up, under the effect-mesh rule. Your own buildings'
// are not drawn.

// Outline is one range outline drawn this frame: the building (its index
// in world.Buildings) and how strongly (it fades in as you come near).
type Outline struct {
	Bldg  int
	Alpha float32
}

// outlines adds the range outline of the nearest standing enemy building
// near your 社畜 to f.Outlines and, as a decal, to f.Zones. Where two
// buildings' outlines crossed they read as an X of dashes (the look
// review of M5), and the nearer one is the one about to shoot.
func outlines(f *Frame, w *world.World) {
	f.Outlines = f.Outlines[:0]
	if f.Own < 0 || f.Own >= len(f.Units) || w == nil {
		return
	}
	me := &f.Units[f.Own]
	best, bestD := -1, 0.0 // only the nearest is drawn: two crossing outlines read as an X of dashes
	for i := range w.Buildings {
		b := &w.Buildings[i]
		if b.Team == me.Team || f.Bldg[i].Fallen() {
			continue
		}
		lim := b.Range + OutlineNearPx
		d := boxDistPx(b.Box, me.X, me.Y)
		if d > lim {
			continue
		}
		if best >= 0 && d >= bestD {
			continue
		}
		best, bestD = i, d
	}
	if best < 0 {
		return
	}
	b := &w.Buildings[best]
	a := float32(OutlineAlpha * min(1, (b.Range+OutlineNearPx-bestD)/OutlineFadePx))
	f.Outlines = append(f.Outlines, Outline{Bldg: best, Alpha: a})
	cx, cy := boxCentre(b.Box)
	f.Zones = append(f.Zones, Zone{Mesh: RangeMesh(b.Tier), Col: teamCol(b.Team),
		Pose: FxPose{X: cx, Y: cy, SX: 1, SY: 1, SZ: 1, Alpha: a}})
}

// RangeMesh is the outline mesh of a building of tier t.
func RangeMesh(t world.Tier) MeshID { return MeshRange0 + MeshID(min(t, world.TierHQ)) }
