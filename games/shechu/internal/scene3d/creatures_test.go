package scene3d

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The camps' creatures in the picture test (M5, architecture 8.4): the
// creatures themselves never drawn under a structure, the three that
// stand still drawn exactly on the box that blocks, and nothing drawn
// inside one of those.

// creaturePoses are the moments every creature is drawn in: idle, the
// awake rock, the attack at its wind-up and strike, the copier's jam, and
// the die clip held at its end.
var creaturePoses = []struct {
	name string
	t    float32
	down bool
}{{models.ClipIdle, 0.3, false}, {models.ClipWalk, 0.2, false}, {models.ClipWalk, 0.6, false},
	{models.ClipAttack, 0.15, false}, {models.ClipAttack, 0.3, false}, {models.ClipDie, 3, true}}

// creatureSpots is every member of every camp on its spot in every pose,
// facing the camera as the view draws them.
func creatureSpots() []spot {
	var out []spot
	for i, c := range world.Get().Camps {
		for m, k := range c.Members {
			x, y := c.Spots[m].PxF()
			for _, p := range creaturePoses {
				out = append(out, spot{x: x, y: y, yaw: view.SouthYaw, kind: k, clipName: p.name, clip: p.t, down: p.down,
					what: fmt.Sprintf("camp %d member %d %s", i, m, p.name)})
			}
		}
	}
	return out
}

// TestCreaturesDrawnFree: every creature on its spot in every pose, and
// the mugs and notes (which chase within their leash) at the extreme spots
// beside every wall, are never drawn under a structure. The standing ones
// are drawn as units here (asUnits), so their own pixels are checked.
func TestCreaturesDrawnFree(t *testing.T) {
	r := testRenderer(t)
	stride := 4
	if testing.Short() || raceOn {
		stride = 12
	}
	spots := creatureSpots()
	spots = append(spots, wallSpots(stride, world.LayerWalk, world.KindMug)...)
	spots = append(spots, wallSpots(stride, world.LayerWalk, world.KindNote)...)
	r.SetMask(MaskIDs)
	r.asUnits = true
	defer func() { r.SetMask(MaskOff); r.SetTopDown(false, 0, 0); r.noSolids, r.asUnits = false, false }()
	var bad, seen int
	for _, tl := range tilesOf(spots) {
		b, s := checkTile(t, r, tl)
		bad, seen = bad+b, seen+s
	}
	t.Logf("%d creature spots; %d drawn at their own point; %d pixels under a solid", len(spots), seen, bad)
	if seen < len(spots)*9/10 {
		t.Errorf("only %d of %d creatures were found at their own point", seen, len(spots))
	}
}

// TestStandingCreaturesAreTheirBox: the copier, the whiteboard and the
// clock, in every pose, are drawn inside the solid box the host blocks
// with (not one pixel beyond it, a pixel's rasterising aside) and, while
// standing, cover it (their plinth is the box): a 社畜 that stops at the
// box touches what it sees.
func TestStandingCreaturesAreTheirBox(t *testing.T) {
	r := testRenderer(t)
	r.SetMask(MaskIDs)
	r.asUnits = true
	defer func() { r.SetMask(MaskOff); r.SetTopDown(false, 0, 0); r.asUnits = false }()
	for _, s := range creatureSpots() {
		if !world.FixedKind(s.kind) {
			continue
		}
		r.SetTopDown(true, s.x, s.y)
		f := &view.Frame{Own: -1, Units: []view.Unit{{ID: 40, Kind: s.kind, Team: world.TeamNeutral, X: s.x, Y: s.y,
			Yaw: s.yaw, Clip: s.clipName, ClipT: s.clip, ClipSpeed: 1, Alpha: 1, Down: s.down}}}
		img := grab(r, f)
		box := pictureBox(r, world.FootOf(s.kind).Box(world.PX(s.x, s.y)))
		in, out := countUnit(img, box, 40)
		cover := float64(in) / float64(box.Dx()*box.Dy())
		if out > 0 {
			t.Errorf("%s: %d pixels drawn outside its box", s.what, out)
		}
		if !s.down && cover < standCover {
			t.Errorf("%s: covers %.1f%% of its box, want %.0f%%", s.what, 100*cover, 100*standCover)
		}
	}
}

// standCover is how much of its box a standing creature must cover seen
// from above: its plinth is the box, less the half pixel at each edge a
// rasteriser may leave.
const standCover = 0.95

// pictureBox is box b on the top-down picture, in whole pixels (map px are
// picture pixels there).
func pictureBox(r *Renderer, b world.Box) image.Rectangle {
	x0, y0, _ := r.Project(float64(b.X0)/world.Sub, float64(b.Y0)/world.Sub, 0)
	x1, y1, _ := r.Project(float64(b.X1)/world.Sub, float64(b.Y1)/world.Sub, 0)
	return image.Rect(int(math.Round(min(x0, x1))), int(math.Round(min(y0, y1))), int(math.Round(max(x0, x1))), int(math.Round(max(y0, y1))))
}

// countUnit counts unit id's mask pixels inside box and outside it grown by
// a pixel.
func countUnit(img *image.NRGBA, box image.Rectangle, id uint16) (in, out int) {
	grown := box.Inset(-1)
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			if !IsUnitColour(c) || int(c.G)|int(c.B)<<8 != int(id) {
				continue
			}
			p := image.Pt(x, y)
			switch {
			case p.In(box):
				in++
			case !p.In(grown):
				out++
			}
		}
	}
	return in, out
}

// TestNothingDrawnInsideAStandingCreature: 社畜, mugs and notes pushed
// against each copier, whiteboard and clock from 16 ways (phys.SlideFrom
// with its box on, as the host blocks them), walking, swinging, casting
// and fallen, are never drawn inside it. Seen straight down, a pusher and
// the creature, each drawn alone, never share a pixel (overlapTile): the
// top-down depth test of TestTopDownNoUnitUnderASolid alone would miss a
// 社畜's head over a creature shorter than it. The depth test is run too,
// with the creature as the solid it is in mask mode (SrcCreature).
func TestNothingDrawnInsideAStandingCreature(t *testing.T) {
	r := testRenderer(t)
	r.SetMask(MaskIDs)
	defer func() { r.SetMask(MaskOff); r.SetTopDown(false, 0, 0); r.noSolids, r.asUnits = false, false }()
	var bad, shared, n int
	for i, c := range world.Get().Camps {
		for m, k := range c.Members {
			if !world.FixedKind(k) {
				continue
			}
			x, y := c.Spots[m].PxF()
			cr := spot{x: x, y: y, yaw: view.SouthYaw, kind: k, clipName: models.ClipAttack, clip: 0.3,
				what: fmt.Sprintf("camp %d's %s", i, kindNames[k])}
			ps := pressSpots(c.Spots[m], k)
			n += len(ps)
			b, _ := checkTile(t, r, tile{cx: x, cy: y, spots: append(append([]spot{}, ps...), cr)})
			bad += b
			if o, first := overlapAll(r, cr, ps); o > 0 {
				shared += o
				t.Errorf("%s, against %s at (%.1f, %.1f): %d pixels drawn inside it", first.what, cr.what, first.x, first.y, o)
			}
		}
	}
	t.Logf("%d units pressed against the standing creatures: %d pixels under one, %d drawn inside one", n, bad, shared)
	if n < 6*16*3 {
		t.Errorf("only %d units were pressed against the creatures", n)
	}
	if shared > 0 {
		t.Errorf("%d pixels of pressed units are drawn inside a standing creature", shared)
	}
}

// overlapTile is how many pixels of the top-down picture both the standing
// creature cr and unit u cover, each drawn alone in its mask colour.
func overlapTile(r *Renderer, cr, u spot) int {
	r.asUnits = true
	defer func() { r.asUnits = false }()
	r.SetTopDown(true, cr.x, cr.y)
	a := grab(r, &view.Frame{Own: -1, Units: []view.Unit{unitOf(cr, 40)}})
	b := grab(r, &view.Frame{Own: -1, Units: []view.Unit{unitOf(u, 1)}})
	n := 0
	for i := 0; i+3 < len(a.Pix); i += 4 {
		if IsUnitColour(color.NRGBA{a.Pix[i], a.Pix[i+1], a.Pix[i+2], a.Pix[i+3]}) &&
			IsUnitColour(color.NRGBA{b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3]}) {
			n++
		}
	}
	return n
}

// overlapAll is how many pixels of the top-down picture the standing
// creature cr and any of the units us cover, the creature drawn alone and
// the units drawn together, and the unit seen at the first such pixel. It
// finds what overlapTile for each unit would: drawn together, the units
// cover exactly the pixels they cover one by one (each is opaque, and the
// body layers draw what single draws do: TestLayersDrawLikeSingles), so a
// pixel one unit shares with the creature is a unit pixel of the joint
// picture too. Two passes a creature instead of two for each of its 150
// pushers: about 5 s instead of 300 s on CI's software OpenGL.
func overlapAll(r *Renderer, cr spot, us []spot) (n int, first spot) {
	r.asUnits = true
	defer func() { r.asUnits = false }()
	r.SetTopDown(true, cr.x, cr.y)
	a := grab(r, &view.Frame{Own: -1, Units: []view.Unit{unitOf(cr, 0xfff)}})
	f := &view.Frame{Own: -1}
	for i, u := range us {
		f.Units = append(f.Units, unitOf(u, uint16(i+1)))
	}
	b := grab(r, f)
	for i := 0; i+3 < len(a.Pix); i += 4 {
		cb := color.NRGBA{b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3]}
		if !IsUnitColour(color.NRGBA{a.Pix[i], a.Pix[i+1], a.Pix[i+2], a.Pix[i+3]}) || !IsUnitColour(cb) {
			continue
		}
		if n++; n == 1 {
			first = us[max(0, min(int(cb.G)|int(cb.B)<<8-1, len(us)-1))]
		}
	}
	return n, first
}

// unitOf is spot s as a frame's unit with id (a 社畜 or a minion in blue:
// only creatures have a neutral model).
func unitOf(s spot, id uint16) view.Unit {
	team := world.TeamBlue
	if s.kind >= world.KindCopier {
		team = world.TeamNeutral
	}
	return view.Unit{ID: id, Kind: s.kind, Char: kit.CharSales, Team: team, X: s.x, Y: s.y, Yaw: s.yaw,
		Clip: s.clipName, ClipT: s.clip, ClipSpeed: 1, Alpha: 1, Down: s.down}
}

var kindNames = map[world.BodyKind]string{world.KindCopier: "copier", world.KindBoard: "whiteboard", world.KindClock: "clock"}

// pressSpots are units of the kinds that walk pushed against the box of a
// standing creature of kind k at p from 16 ways, until blocked, each in
// four poses facing it.
func pressSpots(p world.Pt, k world.BodyKind) []spot {
	sp := phys.NewSpace(world.Get())
	sp.SetDynamic(0, world.FootOf(k).Box(p), true)
	cx, cy := p.PxF()
	var out []spot
	for _, uk := range []world.BodyKind{world.KindHero, world.KindMug, world.KindNote} {
		f := world.FootOf(uk)
		for d := range 16 {
			a := float64(d) * math.Pi / 8
			from := world.PX(cx+80*math.Cos(a), cy-80*math.Sin(a))
			if !sp.Free(world.LayerWalk, f, from) {
				continue
			}
			q := sp.SlideFrom(world.LayerWalk, f, from, world.PX(-90*math.Cos(a), 90*math.Sin(a)))
			x, y := q.PxF()
			yaw := float32(a + math.Pi) // facing the creature
			for j, pose := range [][2]any{{models.ClipWalk, float32(0.3)}, {models.ClipAttack, float32(0.25)}, {models.ClipCast, float32(0.3)}, {models.ClipDie, float32(3)}} {
				name := pose[0].(string)
				if uk != world.KindHero && name == models.ClipCast {
					continue
				}
				out = append(out, spot{x: x, y: y, yaw: yaw + float32(j)*math.Pi/2*float32(d%2), kind: uk, clipName: name, clip: pose[1].(float32),
					down: name == models.ClipDie, what: fmt.Sprintf("kind %d pressed from %d/16 %s", uk, d, name)})
			}
		}
	}
	return out
}

// TestCampFightDraws: a camp fight on screen (the six 社畜 of the bench's
// worst fight round a camp, every creature of the camps in view drawn)
// stays within the draw budget: a camp's creatures add their plinths'
// one batch, and bodies of one kind share the layers.
func TestCampFightDraws(t *testing.T) {
	r := testRenderer(t)
	r.SetDetail(2)
	defer func() { r.SetDetail(1); r.cam.DebugInfo.On = false }()
	r.cam.DebugInfo.On = true
	for _, k := range []world.CampKind{world.CampCopier, world.CampMugs, world.CampMeeting, world.CampClock} {
		f := campFight(k)
		r.render(f)
		n := r.cam.DebugInfo.DrawnParts()
		t.Logf("a fight at blue's %d camp: %d units, %d draws (%d body layers)", k, len(f.Units), n, r.bodies.used)
		if n > maxCampFightDraws {
			t.Errorf("a fight at camp kind %d takes %d Tetra3D draws, over %d", k, n, maxCampFightDraws)
		}
	}
}

// maxCampFightDraws is TestCampFightDraws's bound: the static world in view
// (at most 26), the blob, ring and plinth batches and a few body layers.
const maxCampFightDraws = 40

// campFight is six 社畜 fighting at blue's camp of kind k with its
// creatures awake, a wave of minions passing on the nearest lane, and the
// camera over the camp.
func campFight(k world.CampKind) *view.Frame {
	c := world.Get().Camps[2*int(k)]
	hx, hy := c.Home.PxF()
	f := &view.Frame{Own: 0, Cam: view.CameraPose{FX: hx, FY: hy + 40, Pitch: view.CamPitchDeg, Dist: view.CamDist, FovY: view.CamFovYDeg}}
	for m, mk := range c.Members {
		x, y := c.Spots[m].PxF()
		f.Units = append(f.Units, view.Unit{ID: uint16(32 + m), Kind: mk, Team: world.TeamNeutral, X: x, Y: y, Yaw: view.SouthYaw,
			Clip: models.ClipAttack, ClipT: 0.2, ClipSpeed: 1, Alpha: 1})
	}
	clips := []string{models.ClipWalk, models.ClipAttack, models.ClipCast}
	sp := phys.NewSpace(world.Get())
	for i := range 6 {
		a := float64(i)*math.Pi/3 + 0.3
		want := world.PX(hx+95*math.Cos(a), hy+70*math.Sin(a))
		p := sp.PlaceNear(world.LayerWalk, world.FootOf(world.KindHero), want, want)
		x, y := p.PxF()
		f.Units = append(f.Units, view.Unit{ID: uint16(1 + i), Kind: world.KindHero, Char: crowdChars[i], Team: world.Team(i % 2),
			X: x, Y: y, Yaw: float32(a + math.Pi), Clip: clips[i%3], ClipT: 0.25, ClipSpeed: 1, Alpha: 1, Mine: i == 0, Ally: i%2 == 0})
	}
	return f
}

// TestAStandingCreatureCatchesAGhost is the canary of the test above: a
// 社畜 whose foot is 10 px inside the copier's box (its body, narrower
// than its foot facing the copier, then a few px in) is caught as drawn
// inside it, and one whose foot touches the box is not.
func TestAStandingCreatureCatchesAGhost(t *testing.T) {
	r := testRenderer(t)
	r.SetMask(MaskIDs)
	defer func() { r.SetMask(MaskOff); r.SetTopDown(false, 0, 0) }()
	c := world.Get().Camps[0]
	x, y := c.Spots[0].PxF()
	in := float64(world.FootOf(world.KindCopier).HW)/world.Sub + 12 - 10 // a 24 px foot's centre, its foot 10 px into the box
	cr := spot{x: x, y: y, yaw: view.SouthYaw, kind: world.KindCopier, clipName: models.ClipIdle}
	ghost := spot{x: x + in, y: y, yaw: math.Pi, kind: world.KindHero, clipName: models.ClipWalk, clip: 0.3}
	// overlapAll, which the test above uses, must catch it among the
	// pushers that do not reach in, as overlapTile does alone.
	pushers := pressSpots(c.Spots[0], world.KindCopier)
	if o := overlapTile(r, cr, ghost); o == 0 {
		t.Errorf("a 社畜 10 px inside the copier's box was not caught")
	}
	if o, first := overlapAll(r, cr, append(append([]spot{}, pushers...), ghost)); o == 0 || first != ghost {
		t.Errorf("among %d pushers, a 社畜 10 px inside the copier's box was not caught (%d pixels)", len(pushers), o)
	}
	ghost.x += 10
	if o := overlapTile(r, cr, ghost); o != 0 {
		t.Errorf("a 社畜 touching the copier's box shares %d pixels with it", o)
	}
	if o, _ := overlapAll(r, cr, append(append([]spot{}, pushers...), ghost)); o != 0 {
		t.Errorf("pushers and a 社畜 touching the copier's box share %d pixels with it", o)
	}
}

// TestStandingCreaturesAreStretched: each standing creature's widest pose,
// stretched by its fit, reaches its box's sides within FitMargin and a
// hundredth of a unit, and never past them.
func TestStandingCreaturesAreStretched(t *testing.T) {
	r := testRenderer(t)
	for s, fit := range r.assets.Fits {
		m := r.assets.Models[s]
		if len(m.GLB) == 0 {
			t.Skip("the models' bytes are dropped after the upload")
		}
		var ax, az float64
		for _, c := range m.Clips {
			for i := 0; i <= 30; i++ {
				vs, err := models.Pose(m, c, float32(i)/30)
				if err != nil {
					t.Fatal(err)
				}
				for _, v := range vs {
					ax, az = max(ax, math.Abs(float64(v[0]))), max(az, math.Abs(float64(v[2])))
				}
			}
		}
		f := world.FootOf(s.Kind)
		hx, hz := float64(f.HW)/world.Sub/world.PxPerUnit, float64(f.HH)/world.Sub/world.PxPerUnit
		for _, c := range [][3]float64{{ax * float64(fit[0]), hx, 0}, {az * float64(fit[1]), hz, 1}} {
			if c[0] > c[1]-FitMargin+1e-4 || c[0] < c[1]-FitMargin-0.01 {
				t.Errorf("%s: axis %v reaches %.4f units, its box %.4f", s.Name(), c[2], c[0], c[1])
			}
		}
	}
	if len(r.assets.Fits) != 3 {
		t.Errorf("%d standing creatures fitted, want 3", len(r.assets.Fits))
	}
}

// planOverlap is how many pixels of tile tl's top-down picture a standing
// creature of the recorded camp run and a unit drawn while it stood both
// cover, each standing creature drawn alone and those units drawn alone
// (TestNothingDrawnInsideAStandingCreature's check over a whole tile); 0
// when the tile has none.
func planOverlap(t *testing.T, r *Renderer, tl tile) int {
	n := 0
	for i, c := range tl.spots {
		if c.stands == 0 {
			continue
		}
		var rest []view.Unit
		for j, s := range tl.spots {
			if s.live&c.stands != 0 {
				rest = append(rest, unitOf(s, uint16(j+1)))
			}
		}
		if len(rest) > 0 {
			n += overlapOne(t, r, tl, unitOf(c, uint16(i+1)), rest)
		}
	}
	return n
}

// withoutStanding is tile tl without the camp run's standing creatures:
// the run's units are drawn at many ticks, some while a creature had
// fallen, so they are held against each creature only by planOverlap,
// which knows when it stood.
func withoutStanding(tl tile) tile {
	out := tl
	out.spots = nil
	for _, s := range tl.spots {
		if s.stands == 0 {
			out.spots = append(out.spots, s)
		}
	}
	return out
}

// overlapOne is planOverlap for one standing creature cr and the units us.
func overlapOne(t *testing.T, r *Renderer, tl tile, cr view.Unit, us []view.Unit) int {
	r.SetTopDown(true, tl.cx, tl.cy)
	r.asUnits = true
	a := grab(r, &view.Frame{Own: -1, Units: []view.Unit{cr}})
	r.asUnits = false
	b := grab(r, &view.Frame{Own: -1, Units: us})
	n := 0
	for i := 0; i+3 < len(a.Pix); i += 4 {
		ca := color.NRGBA{a.Pix[i], a.Pix[i+1], a.Pix[i+2], a.Pix[i+3]}
		cb := color.NRGBA{b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3]}
		if IsUnitColour(ca) && IsUnitColour(cb) {
			if n++; n == 1 {
				id := int(cb.G) | int(cb.B)<<8
				s := tl.spots[max(0, min(id-1, len(tl.spots)-1))]
				t.Errorf("unit %d (%s, kind %d) at (%.1f, %.1f) is drawn inside a standing creature", id, s.what, s.kind, s.x, s.y)
			}
		}
	}
	return n
}
