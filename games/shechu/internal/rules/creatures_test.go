package rules

import (
	"bytes"
	"encoding/gob"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The camps as the picture shows them (M5): one packed record per creature
// on the map, in id order, neutral, on its spot, with the awake bit while
// its camp fights; the camp events; and frames that stay in the budget
// with every camp up and fighting.

// TestPictureOfTheCamps: from 1:00 the picture carries the 16 creatures
// whole and idle on their spots; a 社畜 opening the copier sets its awake
// bit and sends an EvCamp CampWake, and its paper sheets fly as EvShot
// with T ShotCreature.
func TestPictureOfTheCamps(t *testing.T) {
	r := start(t, New(Picks(kit.CharSales, kit.CharIntern), StartAt(time.Minute)), players(2))
	toFight(t, r)
	stepSolid(t, r, nil)
	w := world.Get()
	p := r.State
	if p.NCreatures() != 16 {
		t.Fatalf("%d creature records, want 16", p.NCreatures())
	}
	last := uint16(0)
	for i := range p.NCreatures() {
		u := p.Creature(i)
		c, m, ok := CampOf(u.ID)
		if !ok || u.ID <= last || u.Team != world.TeamNeutral || u.Kind != w.Camps[c].Members[m] || u.HPFrac != 255 ||
			u.Status&UnitAwake != 0 || u.Fade {
			t.Fatalf("record %d: %+v (camp %d member %d ok %v)", i, u, c, m, ok)
		}
		if x, y := w.Camps[c].Spots[m].PxF(); float64(u.X) != x || float64(u.Y) != y {
			t.Errorf("record %d at (%d, %d), its spot is (%v, %v)", i, u.X, u.Y, x, y)
		}
		last = u.ID
	}
	s := StateOf(r.Match)
	place(s, 0, w.Camps[0].Home.Add(world.PX(0, 30)))
	var evs []Event
	for range 2 * sim.TPS {
		evs = append(evs, stepSolid(t, r, map[game.SeatID]Input{0: {Attack: true}})...)
	}
	woke, shots := 0, 0
	for _, e := range evs {
		if e.K == EvCamp && e.T == CampWake && e.N == 0 && e.A == sim.HeroID(0) {
			woke++
		}
		if e.K == EvShot && e.T == ShotCreature && e.A == sim.CreatureID(0, 0) {
			shots++
		}
	}
	cop := r.State.Creature(0)
	if woke != 1 || shots == 0 || cop.Status&UnitAwake == 0 || cop.HPFrac == 255 {
		t.Errorf("woke %d, shots %d, copier record %+v", woke, shots, cop)
	}
}

// TestCampFramesFit: a 6-seat match from 1:00 with 社畜 sent into every
// camp, the waves running: no frame carries more than MaxFrameEvents
// events, and through one persistent encoder every frame stays within the
// worst-frame budget.
func TestCampFramesFit(t *testing.T) {
	r := start(t, New(Picks(kit.CharGeneral, kit.CharAccount, kit.CharMarketing, kit.CharService, kit.CharEngineer, kit.CharSales),
		StartAt(time.Minute)), players(6))
	toFight(t, r)
	s := StateOf(r.Match)
	w := world.Get()
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	camps, maxB := 0, 0
	for f := range 40 * sim.TPS {
		if f%(5*sim.TPS) == 0 {
			for i := range 6 {
				c := (f/(5*sim.TPS) + i) % len(w.Camps)
				place(s, i, s.Space.PlaceNear(world.LayerWalk, world.FootOf(world.KindHero), w.Camps[c].Home.Add(world.PX(0, 40)), w.Camps[c].Home))
			}
		}
		in := map[game.SeatID]Input{}
		for i := range 6 {
			in[game.SeatID(i)] = Input{Attack: true, Ab1: f%90 == i, Ab2: f%150 == i}
		}
		e := stepSolid(t, r, in)
		if len(e) > MaxFrameEvents {
			t.Fatalf("frame %d carries %d events", f, len(e))
		}
		for _, x := range e {
			if x.K == EvCamp {
				camps++
			}
		}
		buf.Reset()
		if err := enc.Encode(wireFrame{State: r.State, Events: e}); err != nil {
			t.Fatal(err)
		}
		if f > 0 {
			maxB = max(maxB, buf.Len())
		}
	}
	t.Logf("camps: %d camp events, max frame %d B", camps, maxB)
	if maxB > worstFrameBytes || camps == 0 {
		t.Errorf("max frame %d B (budget %d), %d camp events", maxB, worstFrameBytes, camps)
	}
}
