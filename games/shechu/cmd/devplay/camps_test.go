package main

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestTheGhostCheckSeesCreatures: the picture level of the ghost check
// fails a 社畜 pictured inside a copier's box (a creature that stands
// still is a solid), and passes one touching it.
func TestTheGhostCheckSeesCreatures(t *testing.T) {
	c := world.Get().Camps[0]
	cx, cy := c.Spots[0].PxF()
	f := world.FootOf(world.KindCopier)
	edge := int16(cx) + int16(f.HW/world.Sub) + 12 // a 24 px foot touching the box's east side
	for _, tc := range []struct {
		x  int16
		ok bool
	}{{edge, true}, {edge - 3, false}} {
		g := newPicGuard()
		p := rules.Picture{Tick: 1, Phase: rules.PhaseFight, Heroes: []rules.HeroPic{{Char: 0, X: tc.x, Y: int16(cy)}}}
		p.Creatures = rules.AppendUnit(p.Creatures, rules.UnitRec{ID: 32, X: int16(cx), Y: int16(cy), HPFrac: 255,
			Team: world.TeamNeutral, Kind: world.KindCopier})
		if err := g.check(&p); (err == nil) != tc.ok {
			t.Errorf("a 社畜 at x %d beside the copier at %.0f: %v, want ok %v", tc.x, cx, err, tc.ok)
		}
	}
}

// TestTheGhostCheckSeesCorpses: a dead 社畜's body, which every guest
// draws where it fell, pictured under a standing copier fails the check;
// beside it passes.
func TestTheGhostCheckSeesCorpses(t *testing.T) {
	c := world.Get().Camps[0]
	cx, cy := c.Spots[0].PxF()
	for _, tc := range []struct {
		x  int16
		ok bool
	}{{int16(cx) + 60, true}, {int16(cx) + 4, false}} {
		g := newPicGuard()
		p := rules.Picture{Tick: 1, Phase: rules.PhaseFight, Heroes: []rules.HeroPic{{Char: 0, X: tc.x, Y: int16(cy), Flags: rules.HeroDead}}}
		p.Creatures = rules.AppendUnit(p.Creatures, rules.UnitRec{ID: 32, X: int16(cx), Y: int16(cy), HPFrac: 255,
			Team: world.TeamNeutral, Kind: world.KindCopier})
		if err := g.check(&p); (err == nil) != tc.ok {
			t.Errorf("a dead 社畜 at x %d by the copier at %.0f: %v, want ok %v", tc.x, cx, err, tc.ok)
		}
	}
}

// TestCampScene: -scene camps' stops follow one another without a gap,
// every shot falls inside its stop, and only the big map's stop holds X.
func TestCampScene(t *testing.T) {
	shots := campShotList()
	n := 0
	for _, st := range campSteps {
		n += len(st.shots)
	}
	if len(shots) != n {
		t.Fatalf("%d shots for %d moments", len(shots), n)
	}
	for _, s := range shots {
		c := int(s.at.Seconds()*10 + 0.5)
		st, _, _, ok := campStepAt(c)
		if !ok || (st.name != s.label && st.name != s.label[:len(s.label)-2]) {
			t.Errorf("shot %s at %d tenths falls in %q", s.label, c, st.name)
		}
	}
	cards := 0
	for c := range 1000 {
		if campCardHeld(c) {
			cards++
		}
	}
	if cards != campSteps[len(campSteps)-1].tenths {
		t.Errorf("X held for %d tenths", cards)
	}
}
