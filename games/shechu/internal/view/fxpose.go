package view

import (
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// How one part is posed at a moment of its life. This is the only place a
// part's motions become a pose, so the effect-mesh rule test samples
// exactly what is drawn.

// fxEnds is where a part's anchors are this frame, map px: the anchor
// itself (a, already pinned or followed and offset), and the two ends of
// a strip or an arc (from, to); and the heights of what is drawn, so an
// arc goes over the roofs between its ends (nil or empty: open ground).
type fxEnds struct {
	ax, ay   float64
	from, to [2]float64
	hg       *worldgen.HeightGrid
	yaw      float32 // an AtAim strip's way
	far      float32 // how far the cast reached, a share of FarPx, for Far parts
}

// fxPiece is a posed part: a decal, a flying piece or a stamp.
type fxPiece struct {
	mesh  MeshID
	pose  FxPose
	col   color.NRGBA
	stamp string
}

// bobHz is how fast pieces bob.
const bobHz = 1.5

// at poses part p t seconds into its life (t counted from its Start), or
// reports that it is not shown then (before or after its life, a blink's
// dark half, a strip of no length).
func (p *FxPart) at(t float64, e fxEnds) (fxPiece, bool) {
	life := float64(p.Life)
	if t < 0 || (life > 0 && t >= life) {
		return fxPiece{}, false
	}
	if p.Blink > 0 && math.Mod(t*float64(p.Blink), 1) >= 0.5 {
		return fxPiece{}, false
	}
	fade := 1.0
	if p.Fade > 0 && life > 0 {
		fade = min(1, (life-t)/float64(p.Fade))
	}
	size := p.size(t)
	if p.Far != 0 {
		size *= 1 + p.Far*(2*min(max(e.far, 0), 1)-1)
	}
	x, y := e.ax, e.ay
	if p.Orbit > 0 {
		a := 2 * math.Pi * float64(p.Rate) * t
		x, y = x+float64(p.Orbit)*math.Cos(a), y-float64(p.Orbit)*math.Sin(a)
	}
	out := fxPiece{mesh: p.Mesh, col: p.Col, stamp: p.Stamp}
	if p.Col2.A != 0 && life > 0 {
		out.col = lerpCol(p.Col, p.Col2, t/life)
	}
	switch {
	case p.Mesh == MeshNone:
		h := float64(p.H) + float64(p.Rise)*t
		if p.H == 0 { // a shout over the head: it drifts up as it fades
			h = StampH + StampRise*t
			if p.Big {
				h += StampBigLift
			}
		}
		out.pose = FxPose{X: x, Y: y, H: h, Alpha: float32(fade)}
	case p.Mesh < nDecals:
		pose, ok := p.decal(t, x, y, size, fade, e)
		if !ok {
			return fxPiece{}, false
		}
		out.pose = pose
	default:
		out.pose = p.flyer(t, x, y, size*float32(max(fade, 0.05)), e)
	}
	return out, true
}

// size is the part's size at t: R0 to R1 eased out over Grow (or its life).
func (p *FxPart) size(t float64) float32 {
	grow := float64(p.Grow)
	if grow <= 0 {
		grow = float64(p.Life)
	}
	u := 1.0
	if grow > 0 {
		u = min(t/grow, 1)
	}
	u = 1 - (1-u)*(1-u)
	return p.R0 + (p.R1-p.R0)*float32(u)
}

// decal is a flat part's pose: a disc of radius size, or a strip from one
// end to the other W px wide.
func (p *FxPart) decal(t, x, y float64, size float32, fade float64, e fxEnds) (FxPose, bool) {
	alpha := p.Alpha
	if alpha == 0 {
		alpha = 1
	}
	alpha *= float32(fade)
	if p.At == AtAim { // a strip size px long from where the caster pressed, the way it aimed
		if size < 2 {
			return FxPose{}, false
		}
		return FxPose{X: e.from[0], Y: e.from[1], Yaw: e.yaw, SX: size / world.PxPerUnit, SY: 1,
			SZ: p.W / world.PxPerUnit, Alpha: alpha}, true
	}
	if p.At == AtPath || p.At == AtLink || p.At == AtShove || p.At == AtHop {
		l := math.Hypot(e.to[0]-e.from[0], e.to[1]-e.from[1])
		if l < 2 {
			return FxPose{}, false
		}
		yaw := YawOf(e.from[0], e.from[1], e.to[0], e.to[1])
		return FxPose{X: e.from[0], Y: e.from[1], Yaw: yaw, SX: float32(l / world.PxPerUnit), SY: 1,
			SZ: p.W / world.PxPerUnit, Alpha: alpha}, true
	}
	return Flat(x, y, float64(size), float32(2*math.Pi*float64(p.Spin)*t), alpha), true
}

// flyer is a flying part's pose: at its height (rising and bobbing), or
// on its arc from the caster to its anchor, spun, leaned and tumbling.
func (p *FxPart) flyer(t, x, y float64, size float32, e fxEnds) FxPose {
	h := float64(p.H) + float64(p.Rise)*t + float64(p.Bob)*math.Sin(2*math.Pi*bobHz*t)
	var yaw float32
	if p.Arc > 0 {
		u := 1.0
		if p.Life > 0 {
			u = t / float64(p.Life)
		}
		h += e.arc(p, x, y) * 4 * u * (1 - u)
		x = e.from[0] + (x-e.from[0])*u
		y = e.from[1] + (y-e.from[1])*u
		if e.hg != nil && e.hg.W > 0 {
			h = max(h, float64(e.hg.At(x, y))+FlyOverRoof) // never through a wall near either end
		}
		yaw = YawOf(e.from[0], e.from[1], e.ax, e.ay)
	}
	return FxPose{X: x, Y: y, H: h, Yaw: yaw,
		Tilt: p.Tilt + float32(2*math.Pi*float64(p.Tumble)*t), Spin: float32(2 * math.Pi * float64(p.Spin) * t),
		SX: size, SY: size, SZ: size, Alpha: 1}
}

// arc is how high p's arc rises above its height from e.from to (x, y):
// its own Arc, or more, so that its top clears the highest roof between
// (the paper flies over the roofs, map.md; the plain shots do the same).
func (e *fxEnds) arc(p *FxPart, x, y float64) float64 {
	a := float64(p.Arc)
	if e.hg == nil || e.hg.W == 0 {
		return a
	}
	top := float64(e.hg.MaxAlong(e.from[0], e.from[1], x, y)) + ShotOverRoof
	return max(a, top-float64(p.H))
}

// FlyOverRoof is the least height a flying piece keeps over what is drawn
// under it, units, near the ends of its arc where the curve is still low.
const FlyOverRoof = 0.25

// teamCol is a team's colour for tinted parts (the HUD's and the rings').
func teamCol(t world.Team) color.NRGBA {
	switch t {
	case world.TeamBlue:
		return color.NRGBA{0x4a, 0x8c, 0xf0, 0xff}
	case world.TeamRed:
		return color.NRGBA{0xe8, 0x48, 0x40, 0xff}
	}
	return color.NRGBA{0xb8, 0xbc, 0xc6, 0xff}
}
