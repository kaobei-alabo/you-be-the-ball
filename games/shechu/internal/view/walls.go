package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// walls is the part of phys.Space the view uses: the stateless free test
// and slide, and the dynamic boxes. *phys.Space is the only implementation
// outside tests; the tests also run the logic on a small fake so they do
// not depend on the whole map.
type walls interface {
	Free(l world.Layer, f world.Foot, p world.Pt) bool
	SlideFrom(l world.Layer, f world.Foot, p, d world.Pt) world.Pt
	SetDynamic(i int, b world.Box, on bool)
}

var _ walls = (*phys.Space)(nil)

// newWalls is a fresh phys.Space over w. Each user (the smoother and the
// predictor) has its own, because they set the dynamic boxes separately.
func newWalls(w *world.World) walls { return phys.NewSpace(w) }

// setDyn turns on the boxes in dyn and every other slot off.
func setDyn(s walls, dyn []world.Box) {
	for i := range phys.MaxDynamic {
		if i < len(dyn) {
			s.SetDynamic(i, dyn[i], true)
		} else {
			s.SetDynamic(i, world.Box{}, false)
		}
	}
}

// layerOf is the mask a kind of body walks on (architecture 3.4).
func layerOf(k world.BodyKind) world.Layer {
	if k == world.KindDispatch || k == world.KindTemp {
		return world.LayerMinionLane
	}
	return world.LayerWalk
}

// dirVec is the unit vector of d on the map (y grows south, so "counter
// clockwise from east" turns toward negative y first), or zero for none.
func dirVec(d Dir8) (x, y float64) {
	if d < 0 || d > 7 {
		return 0, 0
	}
	a := float64(d) * math.Pi / 4
	return math.Cos(a), -math.Sin(a)
}

// DirOf is the direction held by four arrow or WASD keys; opposite keys
// cancel. The screen uses it to fill Model.Held.
func DirOf(up, down, left, right bool) Dir8 {
	dx, dy := 0, 0
	if right {
		dx++
	}
	if left {
		dx--
	}
	if down {
		dy++
	}
	if up {
		dy--
	}
	if dx == 0 && dy == 0 {
		return DirNone
	}
	a := math.Atan2(float64(-dy), float64(dx)) // counter-clockwise from east
	return Dir8((int(math.Round(a/(math.Pi/4))) + 8) % 8)
}

// walkStep is one tick of walking in direction d at speed px/s, in 1/16 px:
// the host's own step (rules.WalkStep, which is sim's), so the prediction
// walks exactly as the host does.
func walkStep(d Dir8, speed float64) world.Pt { return rules.WalkStep(int8(d), speed) }

// scaleStep is p scaled by s, rounded symmetrically.
func scaleStep(p world.Pt, s float64) world.Pt {
	return world.Pt{X: int32(math.Round(float64(p.X) * s)), Y: int32(math.Round(float64(p.Y) * s))}
}

// picPt is a pictured whole-pixel position as a Pt. By the rounding lemma
// (architecture 3.3) it is free whenever the host's exact point was.
func picPt(x, y int16) world.Pt { return world.Pt{X: int32(x) * world.Sub, Y: int32(y) * world.Sub} }
