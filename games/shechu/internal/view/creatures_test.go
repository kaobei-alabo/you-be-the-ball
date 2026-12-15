package view

import (
	"math"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// campScript is a camp's life as the host pictures it, tick by tick: blue's
// copier camp and its mugs appear at tick 10, the mugs' camp wakes at 40,
// resets at 70 (out of play CampFadeSecs, the copier still solid), is back
// at its spots with one more warp at 100, the copier jams at 130 and falls
// at 160, a mug falls at 170.
func campScript(tick int) rules.Picture {
	w := world.Get()
	p := rules.Picture{Tick: uint32(tick), Phase: rules.PhaseFight}
	if tick < 10 {
		return p
	}
	cp, mugs := &w.Camps[0], &w.Camps[2]
	if tick < 160 {
		r := campRec(0, 0, cp.Spots[0], 0)
		if tick >= 130 {
			r.Act = rules.AnimJam
		}
		if tick >= 70 && tick < 100 {
			r.Fade = true
		}
		p.Creatures = rules.AppendUnit(p.Creatures, r)
	}
	for m := range mugs.Members {
		if m == 0 && tick >= 170 {
			continue
		}
		at, warp := mugs.Spots[m], uint8(0)
		switch {
		case tick >= 40 && tick < 100: // chasing east, then out of play where it stood
			at = at.Add(world.PX(float64(min(tick, 70)-40), 0))
		case tick >= 100:
			warp = 1
		}
		r := campRec(2, m, at, warp)
		if tick >= 40 && tick < 70 {
			r.Status |= rules.UnitAwake
		}
		r.Fade = tick >= 70 && tick < 100
		p.Creatures = rules.AppendUnit(p.Creatures, r)
	}
	return p
}

// campRec is member m of camp c at at, as a picture record.
func campRec(c, m int, at world.Pt, warp uint8) rules.UnitRec {
	x, y := at.PxF()
	return rules.UnitRec{ID: creatureID(c, m), X: int16(math.Round(x)), Y: int16(math.Round(y)), HPFrac: 255,
		Team: world.TeamNeutral, Kind: world.Get().Camps[c].Members[m], Warp: warp}
}

// creatureAt is creature id as smoother s draws it at render clock r.
func creatureAt(s *Smoother, r float64, id uint16) (Unit, bool) {
	for _, u := range s.At(r, nil) {
		if u.ID == id {
			return u, u.Alpha > 0 || u.Down // one fading in from 0 is not drawn yet
		}
	}
	return Unit{}, false
}

// TestCampsShowOnEveryGuest: a camp appears, wakes, resets, comes back,
// jams and falls the same on the host (every picture) and on guests that
// get every second or third: what is drawn after each change has reached
// every guest (a guest is at most stride-1 ticks late) is the same look.
func TestCampsShowOnEveryGuest(t *testing.T) {
	copier, mug := creatureID(0, 0), creatureID(2, 0)
	type look struct {
		r          float64
		id         uint16
		there      bool
		clip       string
		down, wake bool
		alpha      [2]float32 // the alpha's bounds
	}
	looks := []look{
		{r: 8, id: copier},
		{r: 30, id: copier, there: true, clip: clipIdle, alpha: [2]float32{1, 1}},
		{r: 30, id: mug, there: true, clip: clipIdle, alpha: [2]float32{1, 1}},
		{r: 55, id: mug, there: true, clip: clipWalk, wake: true, alpha: [2]float32{1, 1}},
		{r: 85, id: copier, there: true, clip: clipIdle, alpha: [2]float32{1, 1}}, // still solid: never faded
		{r: 85, id: mug, there: true, clip: clipIdle, alpha: [2]float32{0.25, 0.6}},
		{r: 99, id: mug}, // faded right out
		{r: 125, id: mug, there: true, clip: clipIdle, alpha: [2]float32{1, 1}},
		{r: 145, id: copier, there: true, clip: clipAttack, alpha: [2]float32{1, 1}}, // jammed: the lid held up
		{r: 175, id: copier}, // gone with its box: no body lies where 社畜 can walk
		{r: 185, id: mug, there: true, clip: clipDie, down: true, alpha: [2]float32{1, 1}},
	}
	for _, stride := range []int{1, 2, 3} {
		s := NewSmoother(world.Get(), nil)
		next := 0
		for tick := 0; tick < 260; tick++ {
			if tick%stride == 0 {
				p := campScript(tick)
				s.Push(&p, time.Duration(tick)*time.Second/60)
			}
			for next < len(looks) && float64(tick) >= looks[next].r+float64(stride) {
				l := looks[next]
				next++
				u, ok := creatureAt(s, l.r, l.id)
				switch {
				case ok != l.there:
					t.Errorf("stride %d, r %.0f: creature %d drawn %v, want %v", stride, l.r, l.id, ok, l.there)
				case !ok:
				case l.clip != "" && u.Clip != l.clip, u.Down != l.down, u.Awake() != l.wake:
					t.Errorf("stride %d, r %.0f: creature %d plays %s (down %v, awake %v), want %s (%v, %v)",
						stride, l.r, l.id, u.Clip, u.Down, u.Awake(), l.clip, l.down, l.wake)
				case u.Alpha < l.alpha[0] || u.Alpha > l.alpha[1]:
					t.Errorf("stride %d, r %.0f: creature %d alpha %.2f, want %.2f..%.2f", stride, l.r, l.id, u.Alpha, l.alpha[0], l.alpha[1])
				}
				if ok && world.FixedKind(u.Kind) && u.Yaw != SouthYaw {
					t.Errorf("stride %d: the copier faces %.2f, not the camera", stride, u.Yaw)
				}
			}
		}
	}
}

// TestAFadingCopierStaysSolid: the predictor's and the guard's walls keep
// a copier's box while it is out of play after a reset, as the host does
// (it never leaves its spot), so your own 社畜 is never predicted into it.
func TestAFadingCopierStaysSolid(t *testing.T) {
	p := campScript(80)
	boxes := dynBoxes(&p, nil)
	want := world.FootOf(world.KindCopier).Box(world.Get().Camps[0].Spots[0])
	if len(boxes) != 1 || boxes[0] != want {
		t.Errorf("a fading copier's boxes: %v, want [%v]", boxes, want)
	}
}

// TestCreatureClips: each record state's clip (creatureClip).
func TestCreatureClips(t *testing.T) {
	for _, c := range []struct {
		name   string
		u      snap
		moving bool
		clip   string
		speed  float32
	}{
		{"idle", snap{kind: world.KindCopier}, false, clipIdle, 1},
		{"awake", snap{kind: world.KindClock, status: uint32(rules.UnitAwake)}, false, clipWalk, AwakeRock},
		{"chasing", snap{kind: world.KindMug, status: uint32(rules.UnitAwake)}, true, clipWalk, 1},
		{"jammed", snap{kind: world.KindCopier, act: rules.AnimJam, status: uint32(rules.UnitAwake)}, false, clipAttack, 1},
		{"telegraph", snap{kind: world.KindClock, act: rules.AnimRing, status: uint32(rules.UnitAwake)}, false, clipWalk, RingShake},
	} {
		clip, _, speed := creatureClip(100, c.u, c.moving)
		if clip != c.clip || speed != c.speed {
			t.Errorf("%s: %s at %.1f, want %s at %.1f", c.name, clip, speed, c.clip, c.speed)
		}
	}
}

// TestSolidCreaturesDrawnWhereTheyBlock: every copier, whiteboard and clock
// the Smoother draws stands exactly on its record's point, and the box
// the predictor walls it with (dynBoxes) is its foot there, so what is
// drawn solid is what blocks, at every render clock of the camp's life.
func TestSolidCreaturesDrawnWhereTheyBlock(t *testing.T) {
	s := NewSmoother(world.Get(), nil)
	for tick := 0; tick < 200; tick++ {
		p := campScript(tick)
		s.Push(&p, time.Duration(tick)*time.Second/60)
		boxes := dynBoxes(&p, nil)
		for _, u := range s.At(float64(tick), nil) {
			if !world.FixedKind(u.Kind) {
				continue
			}
			if u.Down {
				t.Fatalf("tick %d: a fallen solid creature %d is drawn", tick, u.ID)
			}
			at := world.PX(u.X, u.Y)
			found := false
			for i := range p.NCreatures() {
				if c := p.Creature(i); c.ID == u.ID {
					found = picPt(c.X, c.Y) == at
				}
			}
			if !found {
				t.Fatalf("tick %d: creature %d drawn at %v, not at its record", tick, u.ID, at)
			}
			if b := world.FootOf(u.Kind).Box(at); len(boxes) == 0 || boxes[0] != b {
				t.Fatalf("tick %d: drawn box %v, walls %v", tick, b, boxes)
			}
		}
	}
}

// TestASolidCreaturesFallIsFlat: the copier's death plays its flat fall
// (no body is left, smooth.go's bury) at its spot.
func TestASolidCreaturesFallIsFlat(t *testing.T) {
	var s fxState
	s.useWorld(world.Get())
	us := sampleCreatures(0, true)
	e := eventAt(us[0].ID, 0, us[0].X, us[0].Y)
	e.K = rules.EvDeath
	s.event(e, 100, us, 1, nil)
	f := Frame{R: 110}
	s.frame(&f, 110)
	if !hasStamp(&f, "報廢") || !hasMesh(&f, MeshBurst) {
		t.Errorf("a fallen copier shows %d stamps, %d zones", len(f.Stamps), len(f.Zones))
	}
}
