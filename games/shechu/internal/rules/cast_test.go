package rules

import (
	"bytes"
	"encoding/gob"
	"reflect"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The abilities as the picture shows them, and the presses through the
// framework.

// meleeSix is the six melee 社畜, by seat.
var meleeSix = []kit.CharID{kit.CharManager, kit.CharService, kit.CharSales, kit.CharGeneral, kit.CharIntern, kit.CharAuditor}

func TestCDPic(t *testing.T) {
	for _, c := range []struct {
		ticks int32
		want  uint8
		secs  float64
	}{
		{0, 0, 0}, {1, 1, 0.1}, {6, 1, 0.1}, {7, 2, 0.2}, {60, 10, 1}, {1200, 200, 20}, {1201, 201, 21},
		{2400, 220, 40}, {2700, 225, 45}, {1 << 20, 254, 74},
	} {
		got := CDPic(c.ticks)
		if got != c.want || CDSecs(got) != c.secs {
			t.Errorf("CDPic(%d) = %d (%v s), want %d (%v s)", c.ticks, got, CDSecs(got), c.want, c.secs)
		}
		if c.ticks < 74*sim.TPS && float64(c.ticks)/sim.TPS > CDSecs(got)+1e-9 {
			t.Errorf("%d ticks show as %v s: a slot would show ready early", c.ticks, CDSecs(got))
		}
	}
	if CDSecs(CDLocked) != -1 {
		t.Error("CDLocked")
	}
}

// place puts seat's 社畜 at p through phys between frames (a tick of its
// own, as the sim tests' teleport).
func place(s *sim.State, seat int, p world.Pt) {
	s.Tick++
	s.Space.Place(&s.Heroes[seat].Body, p, p, s.Tick)
}

// TestPictureOfCasts: the picture shows cooldowns (ability 3 locked below
// level 3), shields, the cast in progress, a zone, a wind-up's circle and
// a flag.
func TestPictureOfCasts(t *testing.T) {
	r := start(t, New(Picks(kit.CharManager, kit.CharAuditor, kit.CharGeneral, kit.CharService)), players(4))
	toFight(t, r)
	s := StateOf(r.Match)
	c := world.PX(1280, 720)
	for i, dx := range []float64{0, 100, -60, 300} {
		place(s, i, c.Add(world.PX(dx, 0)))
	}
	evs := stepSolid(t, r, map[game.SeatID]Input{0: {Ab1: true}, 1: {Ab1: true}, 2: {Ab2: true}})
	if n := len(of(evs, EvCast)); n != 3 {
		t.Fatalf("%d casts", n)
	}
	h, ally := r.State.Heroes[0], r.State.Heroes[2]
	if ally.Shield != 150 || ally.Status&StatusShield == 0 || h.CD[0] != CDPic(600) || h.CD[2] != CDLocked {
		t.Errorf("主管 %+v, 總務 %+v", h, ally)
	}
	for range 20 {
		stepSolid(t, r, nil)
	}
	s.Heroes[2].XP = 220
	s.Heroes[2].Level = 3
	stepSolid(t, r, map[game.SeatID]Input{2: {Ab3: true}})
	zs := r.State.Zones
	kinds := map[uint8]ZonePic{}
	for _, z := range zs {
		kinds[z.Kind] = z
	}
	puddle, power := uint8(kit.CharGeneral*3+1), uint8(kit.CharGeneral*3+2)
	if z, ok := kinds[puddle]; !ok || z.R != 60 || z.Owner != 2 || z.Left != 37 {
		t.Errorf("puddle %+v (zones %+v)", z, zs)
	}
	if z, ok := kinds[power]; !ok || z.R != 140 || r.State.Heroes[2].Flags&HeroCasting == 0 {
		t.Errorf("全棟停電's wind-up %+v", z)
	}
	if z, ok := kinds[ZoneKindFlag]; !ok || z.HP != int16(sim.HeroID(0)) || z.Owner != 1 || z.X != 1280 {
		t.Errorf("flag %+v", z)
	}
}

// TestPressesThroughTheFramework: holding an ability key 100 frames casts
// once; keys held when a seat comes back never cast.
func TestPressesThroughTheFramework(t *testing.T) {
	r := start(t, New(Picks(kit.CharManager, kit.CharService)), players(2))
	toFight(t, r)
	n := 0
	for range 100 {
		n += len(of(stepSolid(t, r, map[game.SeatID]Input{0: {Ab2: true}}), EvCast))
	}
	if n != 1 {
		t.Fatalf("%d casts in 100 held frames", n)
	}
	r.Match.Away(1)
	stepSolid(t, r, nil)
	r.Match.Back(1)
	n = 0
	for range 60 {
		n += len(of(stepSolid(t, r, map[game.SeatID]Input{1: {Ab1: true}}), EvCast))
	}
	if n != 0 {
		t.Fatalf("a key held through Back cast %d times", n)
	}
}

// TestPictureOfM4: the picture shows a decoy (its health and time), a
// 限時動態 marker with the recast flag, a free cast waiting, and an area
// waiting to land with its radius growing (Logo 再大一點: 40 px at the
// press, 120 when it lands).
func TestPictureOfM4(t *testing.T) {
	r := start(t, New(Picks(kit.CharSecretary, kit.CharSales, kit.CharMarketing, kit.CharDesigner)), players(4))
	toFight(t, r)
	s := StateOf(r.Match)
	c := world.PX(1280, 720)
	for i, dx := range []float64{0, 200, -300, 150} {
		place(s, i, c.Add(world.PX(dx, 0)))
		s.Heroes[i].XP, s.Heroes[i].Level = 220, 3
	}
	stepSolid(t, r, map[game.SeatID]Input{0: {Ab3: true}, 2: {Ab2: true}, 3: {Ab3: true}})
	stepSolid(t, r, map[game.SeatID]Input{0: {Ab2: true}})
	kinds := map[uint8]ZonePic{}
	for _, z := range r.State.Zones {
		kinds[z.Kind] = z
	}
	if z, ok := kinds[ZoneKindDecoy]; !ok || z.Owner != 0 || z.HP != 430 || z.X != 1340 || z.Y != 720 || z.Left != 60 {
		t.Errorf("decoy %+v", z)
	}
	if z, ok := kinds[ZoneKindMarker]; !ok || z.Owner != 2 || z.X != 980 || z.Y != 720 || r.State.Heroes[2].Flags&HeroRecast == 0 {
		t.Errorf("marker %+v, flags %b", z, r.State.Heroes[2].Flags)
	}
	logo := uint8(kit.CharDesigner*3 + 2)
	if z, ok := kinds[logo]; !ok || z.R != 41 || z.X != 1280 || z.Y != 720 {
		t.Errorf("the logo a tick after the press %+v", z)
	}
	for range 30 {
		stepSolid(t, r, nil)
	}
	for _, z := range r.State.Zones {
		if z.Kind == logo && z.R != 81 {
			t.Errorf("the logo half way: %+v", z)
		}
	}
	if h := r.State.Heroes[0]; h.Flags&HeroFreeCast == 0 || h.Status&StatusFreeCast == 0 {
		t.Errorf("no free cast shown on 秘書: %+v", h)
	}
}

// TestCastingFramesFit: a 3v3 at level 8 pressing every ability (the six
// melee, then six of M4's eight, then a mix with the decoy, the marker and
// both areas that land later), gathered at the centre among capped waves: every frame comes
// back equal through one persistent encoder and fits the worst-frame
// budget, and no frame carries more than MaxFrameEvents events, the burst
// the budget counts on.
func TestCastingFramesFit(t *testing.T) {
	for _, cast := range [][]kit.CharID{meleeSix, rangedSix, {kit.CharMarketing, kit.CharSecretary, kit.CharLegal, kit.CharGeneral, kit.CharDesigner, kit.CharAuditor}} {
		castingFramesFit(t, cast)
	}
}

// rangedSix is six of the eight 社畜 of M4, by seat.
var rangedSix = []kit.CharID{kit.CharEngineer, kit.CharAccount, kit.CharDesigner, kit.CharHR, kit.CharPM, kit.CharLegal}

// castingFramesFit is TestCastingFramesFit for one cast.
func castingFramesFit(t *testing.T, cast []kit.CharID) {
	r := start(t, New(Picks(cast...)), players(6))
	toFight(t, r)
	s := StateOf(r.Match)
	var buf bytes.Buffer
	enc, dec := gob.NewEncoder(&buf), gob.NewDecoder(&buf)
	maxB, maxEv, zones := 0, 0, 0
	for frame := range 30 * sim.TPS {
		if frame%(5*sim.TPS) == 0 {
			for i := range 6 {
				if h := &s.Heroes[i]; !h.Dead {
					h.XP = 1120
					s.Heroes[i].Level = 8
					place(s, i, world.PX(1280+float64(i%2*2-1)*float64(20+i*12), 720+float64(i*8-20)))
				}
			}
			fillWaves(s)
		}
		in := map[game.SeatID]Input{}
		for i := range 6 {
			press := frame%2 == 0
			in[game.SeatID(i)] = Input{Attack: true, Ab1: press, Ab2: press, Ab3: press, Left: i%2 == 1, Right: i%2 == 0}
		}
		evs := stepSolid(t, r, in)
		f := wireFrame{State: r.State, Events: evs}
		buf.Reset()
		if err := enc.Encode(f); err != nil {
			t.Fatal(err)
		}
		size := buf.Len()
		var got wireFrame
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(normal(got), normal(f)) {
			t.Fatalf("frame %d does not round-trip", frame)
		}
		if frame > 0 {
			maxB, maxEv, zones = max(maxB, size), max(maxEv, len(evs)), max(zones, len(r.State.Zones))
		}
	}
	t.Logf("casting fight %v: max %d B a frame, %d events, %d zones", cast, maxB, maxEv, zones)
	if maxB > worstFrameBytes || maxEv > MaxFrameEvents {
		t.Errorf("a frame is %d B (budget %d) with %d events (most %d)", maxB, worstFrameBytes, maxEv, MaxFrameEvents)
	}
}

// TestABurstIsPaced: a tick with far more events than a frame may carry
// (an area ability into a crowd) sends them over the next frames, in
// order, MaxFrameEvents at most a frame, none lost; the last frame of a
// match sends all that is left.
func TestABurstIsPaced(t *testing.T) {
	r := start(t, New(), players(2))
	m := r.Match.(*match)
	burst := make([]Event, 3*MaxFrameEvents+7)
	for i := range burst {
		burst[i] = Event{K: EvHit, N: int16(i)}
	}
	var got []Event
	for frame := 0; len(got) < len(burst); frame++ {
		var evs []Event
		if frame == 0 {
			evs = append(evs, burst...)
		}
		out := m.pace(evs)
		if len(out) > MaxFrameEvents {
			t.Fatalf("frame %d carries %d events", frame, len(out))
		}
		got = append(got, out...)
		if frame > 10 {
			t.Fatal("the burst never all went")
		}
	}
	for i, e := range got {
		if e.N != int16(i) {
			t.Fatalf("event %d is %d: out of order or lost", i, e.N)
		}
	}
	if len(m.later) != 0 {
		t.Errorf("%d events still waiting", len(m.later))
	}
}

// fillWaves tops every lane up to the minion cap near its middle.
func fillWaves(s *sim.State) {
	for lane := range int8(3) {
		l := &world.Get().Lanes[lane]
		for k := range 9 {
			if s.MinionsOn(world.TeamBlue, lane) < sim.MinionCap {
				s.AddMinions(lane, world.BodyKind(1+k%2), l.Offset(l.Len/2-60-float64(k*8), float64(k%3-1)*20))
			}
		}
	}
}

// of is the events of kind k in evs.
func of(evs []Event, k EvKind) []Event {
	var out []Event
	for _, e := range evs {
		if e.K == k {
			out = append(out, e)
		}
	}
	return out
}
