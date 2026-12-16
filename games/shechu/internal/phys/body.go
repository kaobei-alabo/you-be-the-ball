package phys

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Body is one unit's place in the world. Every field is unexported so that
// only this package can move it; a second move of the same body in one tick
// panics (the stamp), and a fixed body refuses Slide and Sweep.
type Body struct {
	pos, last   world.Pt
	foot        world.Foot
	layer       world.Layer
	warp        uint8
	live, fixed bool
	solid       bool   // the body is itself a dynamic box (copier, clock)
	jumped      bool   // its latest move was a warp, so Last→Pos is no path
	stamp       uint32 // tick+1 of its latest move; 0 means never moved
}

// Pos is where the body is.
func (b *Body) Pos() world.Pt { return b.pos }

// Last is the body's position at the end of the previous tick: where it
// stood before its latest move. A body that has not moved since keeps the
// pair of its latest move, whose hull was checked then.
func (b *Body) Last() world.Pt { return b.last }

// WarpN counts the body's warps; a guest never lerps across a change.
func (b *Body) WarpN() uint8 { return b.warp }

// Live is whether the body is in the world.
func (b *Body) Live() bool { return b.live }

// Foot is the body's foot.
func (b *Body) Foot() world.Foot { return b.foot }

// Layer is the mask the body walks on.
func (b *Body) Layer() world.Layer { return b.layer }

// begin opens a move of b in tick: it panics on a second move in the same
// tick (a rules bug: two systems both moving a unit would make the result
// depend on their order), and records where the body was.
func (b *Body) begin(tick uint32, warp bool) {
	if b.stamp == tick+1 {
		panic(fmt.Sprintf("phys: a second move of one body in tick %d", tick))
	}
	b.stamp = tick + 1
	b.last = b.pos
	b.jumped = warp
}

// Spawn puts b in the world at at, or the nearest free point to it
// (through PlaceNear), and returns where it landed; warp++. It sets the
// body's kind for good: its foot, its layer, and whether it is fixed (the
// copier, the clock and the decoy never walk). Spawn does not take the
// tick's move: a unit spawned this tick may still walk this tick.
func (s *Space) Spawn(b *Body, k world.BodyKind, l world.Layer, at world.Pt, tick uint32) world.Pt {
	f := world.FootOf(k)
	*b = Body{
		foot: f, layer: l, warp: b.warp + 1, live: true,
		fixed: world.FixedKind(k) || k == world.KindDecoy,
		solid: world.FixedKind(k),
		stamp: b.stamp, jumped: true,
	}
	b.pos = s.PlaceNear(l, f, at, at)
	b.last = b.pos
	return b.pos
}

// Despawn takes b out of the world. It keeps its warp count, so a later
// Spawn still counts as a warp to anyone lerping.
func (s *Space) Despawn(b *Body) { b.live = false }

// Check is the hard rule for one live body: free on its layer and outside
// live dynamic boxes, and unless its latest move was a warp, the hull from
// Last to Pos free. A copier or clock is not tested against the dynamic
// boxes, since one of them is its own. A dead body passes.
func (s *Space) Check(b *Body) error {
	if !b.live {
		return nil
	}
	fb := b.foot.Box(b.pos)
	switch {
	case !inMap(b.pos) || !s.g.FreeBox(b.layer, fb):
		return fmt.Errorf("phys: body at %v (foot %v) stands on closed ground of layer %d", b.pos, fb, b.layer)
	case !b.solid && s.hitsDynamic(fb):
		return fmt.Errorf("phys: body at %v (foot %v) stands inside a dynamic box", b.pos, fb)
	case !b.jumped && !s.FreeHull(b.layer, b.foot, b.last, b.pos):
		return fmt.Errorf("phys: the path of a body from %v to %v is not free", b.last, b.pos)
	}
	return nil
}
