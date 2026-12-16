package view

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// teamScene is your 社畜 with an ally near, an ally far across the map, an
// enemy and a second enemy behind it.
func teamScene(c kit.CharID) *Frame {
	return &Frame{R: 600, Units: []Unit{
		{ID: 1, Kind: world.KindHero, Char: c, Team: world.TeamBlue, X: 900, Y: 760, Alpha: 1, Mine: true},
		{ID: 2, Kind: world.KindHero, Char: kit.CharEngineer, Team: world.TeamRed, X: 1000, Y: 760, Alpha: 1},
		{ID: 3, Kind: world.KindHero, Char: kit.CharSales, Team: world.TeamBlue, X: 940, Y: 700, Alpha: 1, Ally: true},
		{ID: 4, Kind: world.KindHero, Char: kit.CharIntern, Team: world.TeamRed, X: 1060, Y: 780, Alpha: 1},
		{ID: 5, Kind: world.KindHero, Char: kit.CharGeneral, Team: world.TeamBlue, X: 2100, Y: 300, Alpha: 1, Ally: true},
	}}
}

// stagesOf counts the stages in play of rec at stage st, and which units
// they are on (b).
func stagesOf(s *fxState, rec *FxRecipe, st uint8) (n int, on map[uint16]bool) {
	on = map[uint16]bool{}
	for _, l := range s.live {
		if l.rec == rec && l.stage == st {
			n++
			on[l.b] = true
		}
	}
	return n, on
}

// TestEachAllyGetsItsPiece: 死線提前 puts its banner on every allied 社畜
// anywhere, you too, and on no enemy; 尾牙紅包 only on those within 160 px.
func TestEachAllyGetsItsPiece(t *testing.T) {
	for _, c := range []struct {
		slot int
		char kit.CharID
		want []uint16
	}{{2, kit.CharPM, []uint16{1, 3, 5}}, {2, kit.CharHR, []uint16{1, 3}}} {
		f := teamScene(c.char)
		var s fxState
		s.event(cast(c.char, c.slot, CastGo), f.R, f.Units, 1, nil)
		n, on := stagesOf(&s, RecipeOf(c.char, c.slot), CastEach)
		if n != len(c.want) {
			t.Errorf("%s: on %d 社畜, want %d", kit.Get(c.char).Ab[c.slot].Name, n, len(c.want))
		}
		for _, id := range c.want {
			if !on[id] {
				t.Errorf("%s: not on unit %d", kit.Get(c.char).Ab[c.slot].Name, id)
			}
		}
		s.frame(f, f.R+0.5*tps)
		if len(f.Shots) < len(c.want) {
			t.Errorf("%s: %d flying pieces half a second in", kit.Get(c.char).Ab[c.slot].Name, len(f.Shots))
		}
	}
}

// TestTheShareJumpsInTurn: 爆紅's EvCast throws the first share, and each
// EvChain jump flies from the unit it leaves, ChainGapSecs after the one
// before; a jump from a unit no longer drawn starts where the last one
// landed (the first: the cast's target).
func TestTheShareJumpsInTurn(t *testing.T) {
	f := teamScene(kit.CharMarketing)
	rec := RecipeOf(kit.CharMarketing, 2)
	var s fxState
	s.event(cast(kit.CharMarketing, 2, CastGo), f.R, f.Units, 1, nil)
	if !s.event(rules.Event{K: rules.EvChain, A: 9, B: 4, N: 1}, f.R, f.Units, 1, nil) { // unit 9 is gone
		t.Fatal("an EvChain is not an effect's")
	}
	s.event(rules.Event{K: rules.EvChain, A: 4, B: 2, N: 2}, f.R, f.Units, 1, nil)
	var jumps []fxLive
	for _, l := range s.live {
		if l.rec == rec && l.stage == CastExtra {
			jumps = append(jumps, l)
		}
	}
	if len(jumps) != 2 {
		t.Fatalf("%d stages for two jumps", len(jumps))
	}
	if d := jumps[1].t0 - jumps[0].t0; math.Abs(d-ChainGapSecs*tps) > 1e-9 || jumps[0].t0-f.R < 1 {
		t.Errorf("the jumps begin %.2f and %.2f ticks after the cast", jumps[0].t0-f.R, jumps[1].t0-f.R)
	}
	if l := jumps[0]; l.sx != 1000 || l.sy != 760 {
		t.Errorf("the jump from a gone unit starts at (%.0f, %.0f), not at the first target", l.sx, l.sy)
	}
	if l := jumps[1]; l.sx != 1060 || l.sy != 780 {
		t.Errorf("the second jump starts at (%.0f, %.0f), not at the unit it leaves", l.sx, l.sy)
	}
}

// TestDelayedAreasLandOnEvLand: 法院傳票's circle and Logo 再大一點's logo
// show from the press, and their landing plays at the sim's EvLand, where
// it says.
func TestDelayedAreasLandOnEvLand(t *testing.T) {
	for _, c := range [][2]int{{int(kit.CharLegal), 0}, {int(kit.CharDesigner), 2}} {
		ch, slot := kit.CharID(c[0]), c[1]
		f := teamScene(ch)
		var s fxState
		s.event(cast(ch, slot, CastGo), f.R, f.Units, 1, nil)
		if n, _ := stagesOf(&s, RecipeOf(ch, slot), CastLand); n != 0 {
			t.Fatalf("%s lands at the press", kit.Get(ch).Ab[slot].Name)
		}
		e := rules.Event{K: rules.EvLand, A: 1, X: 1010, Y: 770, N: int16(AbilityID(ch, slot))}
		if !s.event(e, f.R+48, f.Units, 1, nil) {
			t.Fatal("an EvLand is not an effect's")
		}
		s.frame(f, f.R+50)
		found := false
		for _, z := range f.Zones {
			found = found || (z.Mesh == MeshBurst && z.Pose.X == 1010 && z.Pose.Y == 770)
		}
		if !found {
			t.Errorf("%s: no landing at the EvLand's point", kit.Get(ch).Ab[slot].Name)
		}
	}
}

// TestAPostLandsWhenItArrives: 觸及率's post is the sim's shot (the shot
// stays the shot's), and its landing plays N ticks after it leaves,
// bigger for a target far away.
func TestAPostLandsWhenItArrives(t *testing.T) {
	sizeAt := func(tx float64) float64 {
		f := teamScene(kit.CharMarketing)
		f.Units[1].X = tx
		var s fxState
		e := rules.Event{K: rules.EvShot, A: 1, B: 2, X: 900, Y: 760, N: 20, T: ShotFromAbility}
		if s.event(e, f.R, f.Units, 1, nil) {
			t.Fatal("the post's shot was taken as only an effect's")
		}
		if n, _ := stagesOf(&s, RecipeOf(kit.CharMarketing, 0), CastLand); n != 1 {
			t.Fatalf("%d landings", n)
		}
		s.frame(f, f.R+19)
		if len(f.Zones) != 0 {
			t.Error("the post lands before it arrives")
		}
		s.frame(f, f.R+20+0.1*tps)
		for _, z := range f.Zones {
			if z.Mesh == MeshBurst {
				return float64(z.Pose.SX)
			}
		}
		t.Fatal("no burst where it lands")
		return 0
	}
	if near, far := sizeAt(940), sizeAt(1100); far <= near*1.3 {
		t.Errorf("the far landing (%.2f) is not bigger than the near one (%.2f)", far, near)
	}
}

// zonePic is a picture at tick with the given zones and your 社畜 at (x, y).
func zonePic(tick uint32, x, y int16, zs ...rules.ZonePic) *rules.Picture {
	return &rules.Picture{Tick: tick, Zones: zs, Heroes: []rules.HeroPic{{X: x, Y: y}}}
}

// hasMesh is whether frame f shows mesh m on the ground or in the air.
func hasMesh(f *Frame, m MeshID) bool {
	for _, z := range f.Zones {
		if z.Mesh == m {
			return true
		}
	}
	for _, s := range f.Shots {
		if s.Mesh == m {
			return true
		}
	}
	return false
}

// TestTheMarkerAndTheReturn: 限時動態's marker shows where the picture puts
// it; the EvRecast is her return, a streak from where she was drawn the
// frame before to the marker; the marker gone, it shows no more.
func TestTheMarkerAndTheReturn(t *testing.T) {
	f := teamScene(kit.CharMarketing)
	rec := RecipeOf(kit.CharMarketing, 1)
	marker := rules.ZonePic{Kind: rules.ZoneKindMarker, Owner: 0, X: 800, Y: 760, Left: 40}
	var s fxState
	s.push(zonePic(600, 900, 760, marker))
	s.frame(f, 601)
	if !hasMesh(f, MeshStory) || !hasMesh(f, MeshPin) {
		t.Fatal("the marker does not show")
	}
	s.push(zonePic(610, 800, 760))
	f.Units[0].X = 800 // the warp snaps her to the marker
	if !s.event(rules.Event{K: rules.EvRecast, A: 1, X: 800, Y: 760, N: int16(AbilityID(kit.CharMarketing, 1))}, 610, f.Units, 1, nil) {
		t.Fatal("an EvRecast is not an effect's")
	}
	if n, _ := stagesOf(&s, rec, CastBack); n != 1 {
		t.Fatalf("%d returns", n)
	}
	if l := s.live[len(s.live)-1]; l.sx != 900 || l.sy != 760 {
		t.Errorf("the return starts at (%.0f, %.0f), not where she was drawn before it", l.sx, l.sy)
	}
	s.frame(f, 611)
	if hasMesh(f, MeshStory) {
		t.Error("the marker still shows after the return")
	}
	if !hasMesh(f, MeshStreak) {
		t.Error("no streak back to the marker")
	}
}

// TestBurnoutIsWhatThePictureSays: 爆肝 shows only when the picture says
// StatusBurnout (the sim's own status kind); a plain slow just after the
// all-nighter's reach ends is a slow, not 爆肝 (the view used to guess).
func TestBurnoutIsWhatThePictureSays(t *testing.T) {
	f := teamScene(kit.CharEngineer)
	var s fxState
	f.Units[0].Status = StatusReach
	s.frame(f, 600)
	f.Units[0].Status = StatusSlow
	s.frame(f, 610)
	if f.Units[0].Status&StatusBurnout != 0 || hasMesh(f, MeshCloud) {
		t.Error("an enemy's slow after the all-nighter is drawn as 爆肝")
	}
	f.Units[0].Status = StatusBurnout
	s.frame(f, 620)
	if !hasMesh(f, MeshCloud) {
		t.Error("the picture's 爆肝 has no cloud")
	}
}

// TestTheChairmanStandsAndFalls: the 董事長立牌 is seen set (its landing)
// and stands on its carpet while pictured; when it goes it lies flat.
func TestTheChairmanStandsAndFalls(t *testing.T) {
	f := teamScene(kit.CharSecretary)
	rec := RecipeOf(kit.CharSecretary, 2)
	decoy := rules.ZonePic{Kind: rules.ZoneKindDecoy, Owner: 0, X: 960, Y: 760, Left: 60, HP: 350}
	var s fxState
	s.push(zonePic(600, 900, 760, decoy))
	if n, _ := stagesOf(&s, rec, CastLand); n != 1 {
		t.Fatalf("%d landings when the decoy appears", n)
	}
	s.push(zonePic(601, 900, 760, decoy))
	if n, _ := stagesOf(&s, rec, CastLand); n != 1 {
		t.Fatal("the same decoy landed twice")
	}
	s.frame(f, 602)
	if !hasMesh(f, MeshCarpet) {
		t.Error("no carpet under the decoy")
	}
	s.push(zonePic(640, 900, 760))
	s.frame(f, 650)
	if !hasMesh(f, MeshCardboard) || hasMesh(f, MeshCarpet) {
		t.Error("the decoy gone does not lie flat")
	}
}

// TestTheCodeLineGoesTheWayItAims: 緊急上線 writes its line toward its
// target, or with none along the way the engineer faces, from where it
// pressed, 200 px long once written.
func TestTheCodeLineGoesTheWayItAims(t *testing.T) {
	for _, c := range []struct {
		b   int
		yaw float32
	}{{2, 0}, {0, math.Pi / 2}} {
		f := teamScene(kit.CharEngineer)
		f.Units[0].Yaw = math.Pi / 2 // facing north
		var s fxState
		e := cast(kit.CharEngineer, 0, CastGo)
		e.B, e.X, e.Y = 0, 900, 760
		if c.b != 0 {
			e.B = 2
		}
		s.event(e, f.R, f.Units, 1, nil)
		s.frame(f, f.R+0.3*tps)
		var code *Zone
		for i := range f.Zones {
			if f.Zones[i].Mesh == MeshCode {
				code = &f.Zones[i]
			}
		}
		if code == nil {
			t.Fatal("no line of code")
		}
		if math.Abs(float64(code.Pose.Yaw-c.yaw)) > 1e-3 || math.Abs(float64(code.Pose.SX)*world.PxPerUnit-200) > 1 {
			t.Errorf("target %d: the line is at yaw %.2f, %.0f px long", c.b, code.Pose.Yaw, float64(code.Pose.SX)*world.PxPerUnit)
		}
	}
}

// TestTheRevisionHeatsUp: 改稿第 27 版's zone stays where it was laid and
// turns from yellow to red over its four seconds.
func TestTheRevisionHeatsUp(t *testing.T) {
	f := teamScene(kit.CharDesigner)
	var s fxState
	s.event(cast(kit.CharDesigner, 1, CastGo), f.R, f.Units, 1, nil)
	f.Units[1].X = 1100 // the target walks out
	red := func(at float64) (float64, uint8) {
		s.frame(f, f.R+at*tps)
		for _, z := range f.Zones {
			if z.Mesh == MeshZone {
				return z.Pose.X, z.Col.G
			}
		}
		t.Fatalf("no zone at %.1f s", at)
		return 0, 0
	}
	x0, g0 := red(0.2)
	x1, g1 := red(3.6)
	if x0 != 1000 || x1 != 1000 {
		t.Errorf("the zone moved: %.0f, %.0f", x0, x1)
	}
	if g1 >= g0 {
		t.Errorf("the zone does not get hotter: green %d then %d", g0, g1)
	}
}
