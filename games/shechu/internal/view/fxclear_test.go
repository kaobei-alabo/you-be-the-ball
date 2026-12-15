package view

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// wallSides are 社畜 spots pressed against a wall on each side: free for
// a 社畜's foot, with closed ground 13 px away east, west, north or south
// (its centre 12 px from the wall, as near as it can stand).
func wallSides(t *testing.T, ws walls) map[string][]world.Pt {
	t.Helper()
	foot := world.FootOf(world.KindHero)
	dirs := map[string][2]float64{"east": {1, 0}, "west": {-1, 0}, "north": {0, -1}, "south": {0, 1}}
	out := map[string][]world.Pt{}
	for y := 100.0; y < 1340; y += 6 {
		for x := 100.0; x < 2460; x += 6 {
			if !ws.Free(world.LayerWalk, foot, world.PX(x, y)) {
				continue
			}
			for name, d := range dirs {
				if len(out[name]) < 40 && !ws.Free(world.LayerWalk, propFoot, world.PX(x+d[0]*24, y+d[1]*24)) {
					out[name] = append(out[name], world.PX(x, y))
				}
			}
		}
	}
	for name, d := range dirs {
		if len(out[name]) < 10 {
			t.Fatalf("only %d spots with a wall to the %s (%v)", len(out[name]), name, d)
		}
	}
	return out
}

// TestPropsStayOffWalls: every raised piece set beside its unit (a cast's,
// a status look's or a lasting look's), its unit pressed against a wall
// on any side, is drawn over free ground; and without clearOf some of
// them would stand in the wall.
func TestPropsStayOffWalls(t *testing.T) {
	ws := realWalls(t)
	s := fxState{walls: ws}
	var parts []*FxPart
	for c := range kit.CharID(kit.NChars) {
		for k := range 3 {
			r := RecipeOf(c, k)
			for st := range r.Stages {
				for i := range r.Stages[st] {
					parts = append(parts, &r.Stages[st][i])
				}
			}
			for i := range r.Lasting {
				parts = append(parts, &r.Lasting[i])
			}
		}
	}
	for j := range statusList {
		for i := range statusList[j].Parts {
			parts = append(parts, &statusList[j].Parts[i])
		}
	}
	inWall, props := 0, 0
	for side, spots := range wallSides(t, ws) {
		for _, p := range parts {
			if p.Off == [2]float32{} || p.H < propH || p.Mesh < nDecals && p.Mesh != MeshNone {
				continue
			}
			props++
			for _, at := range spots {
				x, y := at.PxF()
				if !ws.Free(world.LayerWalk, propFoot, world.PX(x+float64(p.Off[0]), y+float64(p.Off[1]))) {
					inWall++
				}
				if gx, gy := s.clearOf(p, x, y); !ws.Free(world.LayerWalk, propFoot, world.PX(gx, gy)) {
					t.Fatalf("%s wall: %s drawn at (%.0f, %.0f) inside a solid (unit at %.0f, %.0f)", side, meshNames[p.Mesh], gx, gy, x, y)
				}
			}
		}
	}
	if props == 0 || inWall == 0 {
		t.Fatalf("%d props, %d would stand in a wall without clearOf: the test proves nothing", props, inWall)
	}
	t.Logf("%d prop placements beside a wall moved off it", inWall)
}

// TestTheBoardSwapsSides: 站立會議's kanban board, 30 px west of its ally,
// is drawn east of an ally pressed against a wall to its west (the cast
// path through playLive uses clearOf).
func TestTheBoardSwapsSides(t *testing.T) {
	ws := realWalls(t)
	at := wallSides(t, ws)["west"][0]
	x, y := at.PxF()
	f := &Frame{R: 600, Units: []Unit{
		{ID: 1, Kind: world.KindHero, Char: kit.CharPM, Team: world.TeamBlue, X: x + 40, Y: y, Alpha: 1, Mine: true},
		{ID: 2, Kind: world.KindHero, Char: kit.CharSales, Team: world.TeamBlue, X: x, Y: y, Alpha: 1, Ally: true},
	}}
	s := fxState{walls: ws}
	s.event(rules.Event{K: rules.EvCast, A: 1, B: 2, X: int16(x + 40), Y: int16(y), N: int16(AbilityID(kit.CharPM, 1))}, f.R, f.Units, 1, nil)
	f.R = 630
	f.Shots, f.Zones, f.Stamps = nil, nil, nil
	s.frame(f, f.R)
	for _, sh := range f.Shots {
		if sh.Mesh == MeshBoard {
			if sh.X <= x {
				t.Fatalf("the board is drawn at x %.0f, west of its ally at %.0f against a west wall", sh.X, x)
			}
			return
		}
	}
	t.Fatal("no board drawn")
}
