package scene3d

import (
	"image/color"
	"math"

	"github.com/solarlune/tetra3d"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The camps' creatures in 3D (M5). The owner's hard rule makes the three
// that stand still (the copier, the whiteboard and the clock) solid boxes
// while they live, and what is drawn solid must be exactly what blocks. A
// model is fitted to its foot by its widest reach in any direction
// (models: half the foot's short side), which for those three oblong
// feet left a 社畜 stopping 7 to 12 px short of what it saw. So each is
// drawn on a plinth that is its box, to the pixel, and its model is
// stretched across the box in both ground axes (never up) until its
// widest pose touches the box's sides (fitFixed): a 社畜 pressed against
// one touches what it sees. They always face the camera (view), so the
// model's axes are the map's.
//
// Their rings tell a camp's state: grey and dashed while it waits, green
// and dashed while it fights (neutral colours, architecture 6.7: neither
// team's, and dashed so a creature is never read as a 社畜 or a minion).
// A standing creature's ring is a rectangle just inside its box, on its
// plinth, where a round one would hide under the plinth.

// The creature looks' numbers.
const (
	// PlinthH is how high a standing creature's plinth is (units): above
	// the markers, low enough that the creature on it is what you see.
	PlinthH = 0.08
	// FitMargin is how far inside its box a stretched creature's widest
	// pose stays (units): a quarter of a map pixel, so no part of it is
	// drawn over the box's edge.
	FitMargin = 0.25 / world.PxPerUnit
	// FrameW is how wide a standing creature's rectangular ring is (px).
	FrameW = 4.0
	// fitSamples is how many poses a second fitFixed reads of each clip.
	fitSamples = 30
	// ClockRise is how much taller than its model the punch clock is
	// drawn: as modelled it is a small box a 社畜 pressed against it from
	// the south hides, health bar and all (the look review of M5); risen,
	// its face and card slot stand over a 社畜's head. Only upward: its
	// box on the ground is unchanged.
	ClockRise = view.ClockRise
)

// riseOf is how much a standing creature of kind k is drawn taller.
func riseOf(k world.BodyKind) float32 {
	if k == world.KindClock {
		return ClockRise
	}
	return 1
}

// The rings and plinth colours of creatures.
var (
	CreatureRingIdle  = color.NRGBA{0xb8, 0xbc, 0xc6, 0xff} // waiting: grey
	CreatureRingAwake = color.NRGBA{0x58, 0xd0, 0x68, 0xff} // fighting: the HUD's camp green
	PlinthSide        = color.NRGBA{0x22, 0x24, 0x2a, 0xff}
	PlinthTop         = color.NRGBA{0x2e, 0x30, 0x38, 0xff} // dark: a low rim the creature stands in, not a grey slab it sits on
	PlinthEdge        = color.NRGBA{0xd8, 0xc0, 0x40, 0xff} // a yellow edge: the floor marking round a machine
)

// frameLift is how far over the plinth's top the frame lies (units).
const frameLift = 0.005

// The creatures' ring styles, after a unit's three.
const (
	ringIdle ringStyle = iota + ringEnemy + 1
	ringAwake
)

// creatureRing is the ring style of creature u.
func creatureRing(u *view.Unit) ringStyle {
	if u.Awake() {
		return ringAwake
	}
	return ringIdle
}

// fitFixed is how much a standing creature's model is stretched along its
// X and Z (the map's x and y: it faces south) so its widest pose in any
// clip just fits its box, FitMargin inside. Poses are read with
// models.Pose at fitSamples a second over every clip.
func fitFixed(m models.Model, k world.BodyKind) ([2]float32, error) {
	f := world.FootOf(k)
	hx := float64(f.HW)/world.Sub/world.PxPerUnit - FitMargin
	hz := float64(f.HH)/world.Sub/world.PxPerUnit - FitMargin
	var ax, az float64
	for _, c := range m.Clips {
		for i := 0; i <= int(math.Ceil(clipSecs(c)*fitSamples)); i++ {
			vs, err := models.Pose(m, c, float32(i)/fitSamples)
			if err != nil {
				return [2]float32{1, 1}, err
			}
			for _, v := range vs {
				ax, az = max(ax, math.Abs(float64(v[0]))), max(az, math.Abs(float64(v[2])))
			}
		}
	}
	if ax <= 0 || az <= 0 {
		return [2]float32{1, 1}, nil
	}
	return [2]float32{float32(hx / ax), float32(hz / az)}, nil
}

// clipSecs is how long a clip of a creature runs (models' clip lengths;
// a looping one is sampled over one turn, a one-shot one to its end).
func clipSecs(name string) float64 {
	switch name {
	case models.ClipWalk:
		return 0.8
	case models.ClipAttack:
		return 0.5
	case models.ClipDie:
		return 0.9
	}
	return 1.2
}

// plinth is a standing creature's box as a slab PlinthH high, sides dark
// and top lighter with a yellow edge, in the model's units before its
// stretch (s): the instance's root is stretched, so the slab is made
// narrower by as much and comes out the box exactly.
func (mk *markers) plinth(k world.BodyKind, s [2]float32) *tetra3d.Mesh {
	key := [3]int{int(k), int(s[0] * 1e4), int(s[1] * 1e4)}
	if m := mk.plinths[key]; m != nil {
		return m
	}
	f := world.FootOf(k)
	hx := float32(float64(f.HW)/world.Sub/world.PxPerUnit) / s[0]
	hz := float32(float64(f.HH)/world.Sub/world.PxPerUnit) / s[1]
	ex, ez := float32(2/world.PxPerUnit)/s[0], float32(2/world.PxPerUnit)/s[1] // the edge, 2 px
	mesh := tetra3d.NewMesh("plinth")
	part := mesh.AddMeshPart(mk.solid)
	var verts []tetra3d.VertexInfo
	var idx []int
	quad := func(c color.NRGBA, p ...[3]float32) {
		n := len(verts)
		for _, q := range p {
			vi := tetra3d.NewVertex(q[0], q[1], q[2], 0, 0)
			vi.Colors = []tetra3d.Color4{colour4(c)}
			verts = append(verts, vi)
		}
		idx = append(idx, n, n+1, n+2, n, n+2, n+3)
	}
	top := func(c color.NRGBA, x0, z0, x1, z1 float32) {
		quad(c, [3]float32{x0, PlinthH, z0}, [3]float32{x0, PlinthH, z1}, [3]float32{x1, PlinthH, z1}, [3]float32{x1, PlinthH, z0})
	}
	top(PlinthTop, -hx+ex, -hz+ez, hx-ex, hz-ez)
	top(PlinthEdge, -hx, -hz, hx, -hz+ez)
	top(PlinthEdge, -hx, hz-ez, hx, hz)
	top(PlinthEdge, -hx, -hz+ez, -hx+ex, hz-ez)
	top(PlinthEdge, hx-ex, -hz+ez, hx, hz-ez)
	quad(PlinthSide, [3]float32{-hx, 0, hz}, [3]float32{-hx, PlinthH, hz}, [3]float32{hx, PlinthH, hz}, [3]float32{hx, 0, hz})     // south
	quad(PlinthSide, [3]float32{hx, 0, -hz}, [3]float32{hx, PlinthH, -hz}, [3]float32{-hx, PlinthH, -hz}, [3]float32{-hx, 0, -hz}) // north
	quad(PlinthSide, [3]float32{hx, 0, hz}, [3]float32{hx, PlinthH, hz}, [3]float32{hx, PlinthH, -hz}, [3]float32{hx, 0, -hz})     // east
	quad(PlinthSide, [3]float32{-hx, 0, -hz}, [3]float32{-hx, PlinthH, -hz}, [3]float32{-hx, PlinthH, hz}, [3]float32{-hx, 0, hz}) // west
	mesh.AddVertices(verts...)
	part.AddTriangles(idx...)
	mesh.VertexActiveColorChannel = 0
	mesh.UpdateBounds()
	mk.plinths[key] = mesh
	return mesh
}

// frame is a standing creature's ring: a flat rectangle FrameW px wide
// just inside the edge of its box, on its plinth, in st's colour, every
// other side-piece left out (dashed, as the round creature rings are), in
// the model's units before the stretch s. Inside the box and over the
// plinth, a 社畜 pressed against the box has its foot ring tuck under the
// plinth's edge instead of crossing the frame, which made it look as if it
// stood partly inside (the look review of M5).
func (mk *markers) frame(k world.BodyKind, s [2]float32, st ringStyle) *tetra3d.Mesh {
	key := [3]int{int(k) | 1<<20, int(st), int(s[0]*1e4)<<16 ^ int(s[1]*1e4)}
	if m := mk.rings[key]; m != nil {
		return m
	}
	f := world.FootOf(k)
	hx, hz := float64(f.HW)/world.Sub, float64(f.HH)/world.Sub // px
	col := colour4(withAlpha(ringColour(st), RingAlpha))
	mesh := tetra3d.NewMesh("frame")
	part := mesh.AddMeshPart(mk.mat)
	var verts []tetra3d.VertexInfo
	var idx []int
	piece := func(x0, z0, x1, z1 float64) {
		n := len(verts)
		for _, q := range [4][2]float64{{x0, z0}, {x0, z1}, {x1, z1}, {x1, z0}} {
			vi := tetra3d.NewVertex(float32(q[0]/world.PxPerUnit)/s[0], PlinthH+frameLift, float32(q[1]/world.PxPerUnit)/s[1], 0, 0)
			vi.Colors = []tetra3d.Color4{col}
			verts = append(verts, vi)
		}
		idx = append(idx, n, n+1, n+2, n, n+2, n+3)
	}
	const dashes = 4 // per side
	for i := 0; i < dashes; i += 2 {
		a, b := float64(i)/dashes, float64(i+1)/dashes
		lerpX := func(t float64) float64 { return -hx + t*2*hx }
		lerpZ := func(t float64) float64 { return -hz + t*2*hz }
		piece(lerpX(a), -hz, lerpX(b), -hz+FrameW)
		piece(lerpX(1-b), hz-FrameW, lerpX(1-a), hz)
		piece(-hx, lerpZ(1-b), -hx+FrameW, lerpZ(1-a))
		piece(hx-FrameW, lerpZ(a), hx, lerpZ(b))
	}
	mesh.AddVertices(verts...)
	part.AddTriangles(idx...)
	mesh.VertexActiveColorChannel = 0
	mesh.UpdateBounds()
	mk.rings[key] = mesh
	return mesh
}

// ringColour is the colour of a creature's ring style.
func ringColour(st ringStyle) color.NRGBA {
	if st == ringAwake {
		return CreatureRingAwake
	}
	return CreatureRingIdle
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA { c.A = a; return c }

// creatureSolidColour is the mask colour of a standing creature drawn as
// the solid it is (its body and its plinth): a solid's red, of source
// kind SrcCreature, and its unit id.
func creatureSolidColour(id uint16) color.NRGBA {
	return color.NRGBA{R: 0x10 * (uint8(SrcCreature) + 1), G: uint8(id), B: 0x80 | uint8(id>>8), A: 0xff}
}
