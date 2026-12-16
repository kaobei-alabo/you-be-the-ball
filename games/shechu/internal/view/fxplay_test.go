package view

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// fxScene is two 社畜 apart and a frame to play effects into.
func fxScene() *Frame {
	return &Frame{R: 600, Units: []Unit{
		{ID: 1, Kind: world.KindHero, Char: kit.CharGeneral, Team: world.TeamBlue, X: 900, Y: 760, Alpha: 1, Mine: true},
		{ID: 2, Kind: world.KindHero, Char: kit.CharEngineer, Team: world.TeamRed, X: 1000, Y: 760, Alpha: 1},
	}}
}

// cast is an EvCast of c's slot at stage st by unit 1 at unit 2.
func cast(c kit.CharID, slot int, st uint8) rules.Event {
	return rules.Event{K: rules.EvCast, A: 1, B: 2, X: 880, Y: 760, N: int16(AbilityID(c, slot)), T: st}
}

// TestACastPlaysOnTheRenderClock: a cast shows its parts from the tick it
// is played, follows its anchors, and is gone when its last part ends.
func TestACastPlaysOnTheRenderClock(t *testing.T) {
	f := fxScene()
	var s fxState
	if !s.event(cast(kit.CharGeneral, 1, CastGo), f.R, f.Units, 1, nil) {
		t.Fatal("an EvCast is not an effect's")
	}
	s.frame(f, f.R+tps*0.5)
	if len(f.Zones) != 1 || f.Zones[0].Mesh != MeshPuddle || len(f.Stamps) != 1 || f.Stamps[0].Text != "小心地滑" {
		t.Fatalf("小心地滑 at 0.5 s: zones %v, stamps %v", f.Zones, f.Stamps)
	}
	if p := f.Zones[0].Pose; p.X != 900 || p.Y != 760 || p.SX < 1.8 {
		t.Errorf("the puddle is at (%.0f, %.0f) of scale %.2f", p.X, p.Y, p.SX)
	}
	f.Units[0].X = 700 // the puddle is pinned where it was made
	s.frame(f, f.R+tps*1)
	if f.Zones[0].Pose.X != 900 {
		t.Errorf("the puddle moved with its maker to %.0f", f.Zones[0].Pose.X)
	}
	s.frame(f, f.R+tps*4.1)
	if len(f.Zones) != 0 || len(s.live) != 0 {
		t.Errorf("after 4 s: %d zones, %d stages live", len(f.Zones), len(s.live))
	}
}

// TestOnePuddleAtATime: a unique ability's new cast ends its earlier one.
func TestOnePuddleAtATime(t *testing.T) {
	f := fxScene()
	var s fxState
	s.event(cast(kit.CharGeneral, 1, CastGo), f.R, f.Units, 1, nil)
	s.event(cast(kit.CharGeneral, 1, CastGo), f.R+tps, f.Units, 1, nil)
	s.event(cast(kit.CharGeneral, 0, CastGo), f.R+tps, f.Units, 1, nil)
	if len(s.live) != 2 {
		t.Errorf("%d stages live, want the newer puddle and the charge", len(s.live))
	}
}

// TestCastsOfEveryKind: every stage of every recipe plays without a panic
// and shows something at its sample moment; an unknown ability or stage
// is ignored.
func TestCastsOfEveryKind(t *testing.T) {
	for c := range kit.CharID(kit.NChars) {
		for slot := range 3 {
			stages, at := SampleStages(c, slot)
			for i, st := range stages {
				f := SampleCast(c, slot, st, at[i])
				if len(f.Zones)+len(f.Shots)+len(f.Stamps) == 0 {
					t.Errorf("%s stage %d at %.2f s shows nothing", kit.Get(c).Ab[slot].Name, st, at[i])
				}
			}
		}
	}
	f := fxScene()
	var s fxState
	s.event(rules.Event{K: rules.EvCast, A: 1, N: 99}, f.R, f.Units, 1, nil)
	s.event(rules.Event{K: rules.EvCast, A: 1, N: -1}, f.R, f.Units, 1, nil)
	if len(s.live) != 0 {
		t.Errorf("%d stages from events naming no ability", len(s.live))
	}
}

// TestAWindUpComesFirst: an EvCast with a wind-up shows its wind-up at
// once and goes off when the wind-up ends (sim: T is the wind-up's ticks);
// the blackout's dark disc lies where the caster pressed, though it walked.
func TestAWindUpComesFirst(t *testing.T) {
	f := fxScene()
	var s fxState
	e := cast(kit.CharGeneral, 2, 0)
	e.T = 30
	s.event(e, f.R, f.Units, 1, nil)
	s.frame(f, f.R+10)
	if len(f.Zones) != 1 || f.Zones[0].Mesh != MeshHazard {
		t.Fatalf("during the wind-up: %v", f.Zones)
	}
	f.Units[0].X = 950
	s.frame(f, f.R+35)
	shade := false
	for _, z := range f.Zones {
		if z.Mesh == MeshShade {
			shade = z.Pose.X == 900
		}
	}
	if !shade {
		t.Errorf("after the wind-up no blackout where it was cast: %v", f.Zones)
	}
}

// TestAPanFlies: 甩鍋's pan (an EvShot of kind ShotFromPan) plays its
// throw as well as being a shot; 列管's seal and the pan fly as their
// meshes.
func TestAPanFlies(t *testing.T) {
	f := fxScene()
	var s fxState
	if s.event(rules.Event{K: rules.EvShot, A: 1, B: 2, N: 1, T: ShotFromPan}, f.R, f.Units, 1, nil) {
		t.Error("the pan's shot was taken from the shots")
	}
	s.frame(f, f.R+6)
	if len(f.Shots) != 1 || f.Shots[0].Mesh != MeshPan {
		t.Errorf("the pan's throw shows %v", f.Shots)
	}
	if ShotMesh(ShotFromAbility, int8(kit.CharAuditor)) != MeshSeal || ShotMesh(ShotFromPan, -1) != MeshPan || ShotMesh(ShotFromHero, 0) != MeshNone {
		t.Error("ShotMesh")
	}
}

// TestFlagsFromZones: a 列管 flag in the picture's zones flags its 社畜:
// the flag look and the 「查」 icon.
func TestFlagsFromZones(t *testing.T) {
	f := fxScene()
	var s fxState
	s.push(&rules.Picture{Zones: []rules.ZonePic{{Kind: zoneKindFlag, HP: 2}}})
	s.frame(f, f.R)
	if f.Units[1].Status&StatusFlag == 0 || len(f.Shots) != 1 || f.Shots[0].Mesh != MeshFlag {
		t.Errorf("flagged by a zone: status %b, shots %v", f.Units[1].Status, f.Shots)
	}
}

// TestGoneCasterShowsNothingOfIt: parts on a caster no longer drawn are
// not shown (and a target gone falls back to the event's point).
func TestGoneCasterShowsNothingOfIt(t *testing.T) {
	f := fxScene()
	var s fxState
	s.event(cast(kit.CharSales, 1, CastGo), f.R, f.Units, 1, nil)
	f.Units = f.Units[1:]
	s.frame(f, f.R+tps*0.2)
	if len(f.Zones)+len(f.Stamps) != 0 {
		t.Errorf("應酬 of a caster not drawn shows %d zones, %d stamps", len(f.Zones), len(f.Stamps))
	}
}

// TestStatusLooksFollowTheStatus: a status look shows exactly while its
// bit is set.
func TestStatusLooksFollowTheStatus(t *testing.T) {
	f := fxScene()
	var s fxState
	s.frame(f, f.R)
	if len(f.Shots) != 0 {
		t.Fatal("a look with no status")
	}
	f.Units[1].Status = StatusFlag | StatusShield
	s.frame(f, f.R+10)
	meshes := map[MeshID]bool{}
	for _, sh := range f.Shots {
		meshes[sh.Mesh] = true
	}
	if !meshes[MeshFlag] || !meshes[MeshPie] {
		t.Errorf("flagged and shielded shows %v", meshes)
	}
	f.Units[1].Status, f.Shots = 0, f.Shots[:0]
	s.frame(f, f.R+20)
	if len(f.Shots) != 0 {
		t.Error("the look stayed after the status ended")
	}
}

// TestBlackoutFlickersEnemyBuildings: 全棟停電 near an enemy building
// flickers its lights, and only enemy buildings in reach.
func TestBlackoutFlickersEnemyBuildings(t *testing.T) {
	w := world.Get()
	i := 7 // red's first building
	b := w.Buildings[i].Box
	x, y := float64(b.X0)/world.Sub-60, float64(b.Y0+b.Y1)/2/world.Sub
	f := &Frame{R: 600, Units: []Unit{{ID: 1, Kind: world.KindHero, Team: world.TeamBlue, X: x, Y: y, Alpha: 1}}}
	var s fxState
	// T = 30: the sim's EvCast carries 全棟停電's 0.5 s wind-up.
	s.event(rules.Event{K: rules.EvCast, A: 1, X: int16(x), Y: int16(y), N: int16(AbilityID(kit.CharGeneral, 2)), T: 30}, f.R, f.Units, 1, w)
	seen := map[bool]bool{}
	for k := 0.0; k < 0.5+FlickerSecs; k += 1.0 / 60 {
		s.frame(f, f.R+k*tps)
		seen[f.Bldg[i].Dark] = true
	}
	if !seen[true] || !seen[false] {
		t.Errorf("red's building did not flicker: %v", seen)
	}
	for j := range f.Bldg {
		if j != i && s.flicker[j] >= 0 && w.Buildings[j].Team == world.TeamBlue {
			t.Errorf("own building %d flickered", j)
		}
	}
}

// TestSlotsShowTheirState: cooldown seconds and its share, ability 3
// locked below level 3, a refused press flashing (yours only) and fading,
// a slot just ready flashing.
func TestSlotsShowTheirState(t *testing.T) {
	var s fxState
	var h HUDModel
	own := rules.HeroPic{Char: int8(kit.CharSales), Lvl: 2, CD: [3]uint8{63, 0, 0}, Shield: 40}
	s.hud(&h, 600, own, []rules.HeroPic{own}, true)
	if h.Slots[0].CD != 6.3 || h.Slots[0].Full != 8 || h.Slots[0].Name != "陌生開發" || !h.Slots[2].Locked || h.Slots[1].Locked {
		t.Errorf("slots %+v", h.Slots)
	}
	if h.Shield != 40 || h.Shields[0] != 40 || !h.Card {
		t.Errorf("shield %d / %d, card %v", h.Shield, h.Shields[0], h.Card)
	}
	f := fxScene()
	s.event(rules.Event{K: rules.EvNoTarget, A: 2, N: 1}, 600, f.Units, 1, nil)
	s.event(rules.Event{K: rules.EvNoTarget, A: 1, N: 2}, 600, f.Units, 1, nil)
	own.CD[0], own.Lvl = 0, 3
	s.hud(&h, 600+tps*0.1, own, nil, false)
	if h.Slots[1].NoTarget != 0 || h.Slots[2].NoTarget <= 0.5 || h.Slots[2].Locked {
		t.Errorf("no-target flashes %v %v, locked %v", h.Slots[1].NoTarget, h.Slots[2].NoTarget, h.Slots[2].Locked)
	}
	if h.Slots[0].Fresh != 1 {
		t.Errorf("a slot just ready flashes %v", h.Slots[0].Fresh)
	}
	s.hud(&h, 600+tps*NoTargetSecs, own, nil, false)
	if h.Slots[2].NoTarget != 0 || h.Slots[0].Fresh != 0 {
		t.Error("the flashes do not fade")
	}
}

// TestIconsByKind: a 社畜 shows its status bits, control first, at most
// MaxIcons; a minion its record's bits; a downed unit none.
func TestIconsByKind(t *testing.T) {
	u := Unit{Kind: world.KindHero, Alpha: 1, Status: StatusSlow | StatusStun | StatusShield | StatusFlag | StatusChainImmune}
	got := u.Icons(nil)
	want := []Icon{IconStun, IconSlow, IconShield, IconFlag}
	if len(got) != len(want) {
		t.Fatalf("icons %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("icons %v, want %v", got, want)
		}
	}
	m := Unit{Kind: world.KindDispatch, Alpha: 1, Status: uint32(rules.UnitRooted | rules.UnitSlowed)}
	if got := m.Icons(nil); len(got) != 2 || got[0] != IconRoot || got[1] != IconSlow {
		t.Errorf("a minion shows %v", got)
	}
	u.Down = true
	if len(u.Icons(nil)) != 0 {
		t.Error("a downed unit shows icons")
	}
}

// TestEffectFramesDoNotAllocate: once warm, playing effects allocates
// nothing a frame (the view's Frame is allocation-free, architecture 2.7).
func TestEffectFramesDoNotAllocate(t *testing.T) {
	f := fxScene()
	f.Units[1].Status = StatusFlag
	var s fxState
	for slot := range 3 {
		s.event(cast(kit.CharService, slot, CastGo), f.R, f.Units, 1, nil)
	}
	r := f.R
	s.frame(f, r)
	if n := testing.AllocsPerRun(100, func() { r += 0.5; s.frame(f, r) }); n > 0 {
		t.Errorf("%.1f allocations a frame", n)
	}
}
