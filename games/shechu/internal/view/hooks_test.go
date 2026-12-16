package view

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// The Model's M3 hooks: casts and refused presses reach the effects, the
// HUD slots read the picture's cooldowns, a 社畜 on a forced move is drawn
// where pictured, and a fallen 總公司 collapses only in an Ending by its
// fall.

// fxModel is a model of seat 0 in a 1v1 on the fake field.
func fxModel() *Model {
	return newModel(0, teams2(), &world.World{}, worldgen.HeightGrid{}, Config{Detail: 1}, func() walls { return fakeField() })
}

// fxPieces is how much of the effects a frame shows.
func fxPieces(f *Frame) int {
	n := len(f.Zones) + len(f.Stamps)
	for _, s := range f.Shots {
		if s.Mesh != MeshNone {
			n++
		}
	}
	return n
}

// castTicks are the ticks the test match runs, and the tick of the cast.
const (
	castTicks = 150
	castAt    = 40
)

// playCast runs a 1v1 picture by picture with one EvCast of 臨時開會 by
// seat 0 at castAt. every is how many host ticks each Update brings: 1 is
// the host, 3 a guest that skips frames (it gets only the newest picture,
// and the events of every tick it skipped). It returns how many effect
// pieces each frame showed, by the render clock's whole tick.
func playCast(t *testing.T, every int) map[int]int {
	t.Helper()
	m := fxModel()
	seen := map[int]int{}
	var evs []rules.Event
	for tk := range castTicks {
		if tk == castAt {
			evs = append(evs, rules.Event{K: rules.EvCast, A: 1, B: 2, X: 300, Y: 300,
				N: int16(AbilityID(kit.CharManager, 2))})
		}
		if (tk+1)%every != 0 {
			continue
		}
		me, foe := hp(300, 300, 0), hp(360, 300, 0)
		me.Char, foe.Char = int8(kit.CharManager), int8(kit.CharSales)
		now := tickAt(uint32(tk))
		m.Push(*picOf(uint32(tk), me, foe), evs, now)
		evs = evs[:0]
		f := m.Frame(now)
		seen[int(f.R)] = max(seen[int(f.R)], fxPieces(f))
	}
	return seen
}

// TestCastsShowOnHostAndGuest: a cast plays its effect on the host's
// screen and on a guest's that gets a picture only every third tick, and
// nothing shows before the render clock reaches the cast.
func TestCastsShowOnHostAndGuest(t *testing.T) {
	for _, every := range []int{1, 3} {
		seen := playCast(t, every)
		shown := 0
		for r, n := range seen {
			if r < castAt && n > 0 {
				t.Errorf("every %d: %d effect pieces at render tick %d, before the cast at %d", every, n, r, castAt)
			}
			if r >= castAt && n > 0 {
				shown++
			}
		}
		if shown < 5 {
			t.Errorf("every %d: the cast showed in %d frames, want it to play for a while", every, shown)
		}
	}
}

// TestNoTargetFlashesTheSlot: a refused press of your own flashes its
// slot, and is not taken as anything else.
func TestNoTargetFlashesTheSlot(t *testing.T) {
	m := fxModel()
	me := hp(300, 300, 0)
	me.Char = int8(kit.CharAuditor)
	for tk := range 30 {
		var evs []rules.Event
		if tk == 5 {
			evs = []rules.Event{{K: rules.EvNoTarget, A: 1, N: int16(AbilityID(kit.CharAuditor, 1))}}
		}
		m.Push(*picOf(uint32(tk), me, hp(900, 900, 0)), evs, tickAt(uint32(tk)))
		f := m.Frame(tickAt(uint32(tk)))
		if tk == 29 && f.HUD.Slots[1].NoTarget <= 0 {
			t.Errorf("slot 2 not flashing after a refused press: %+v", f.HUD.Slots)
		}
		if f.HUD.Slots[0].NoTarget > 0 || f.HUD.Slots[2].NoTarget > 0 {
			t.Errorf("tick %d: the wrong slot flashes: %+v", tk, f.HUD.Slots)
		}
	}
}

// TestSlotsReadThePicture: the slots show the picture's cooldowns in
// seconds as rules.CDSecs reads them (tenths to 20 s, whole seconds
// above), and ability 3 locked while the picture says CDLocked.
func TestSlotsReadThePicture(t *testing.T) {
	cases := []struct {
		name   string
		cd     [3]uint8
		lvl    uint8
		want   [3]float32
		locked bool
	}{
		{"ready", [3]uint8{0, 0, 0}, 6, [3]float32{0, 0, 0}, false},
		{"short", [3]uint8{rules.CDPic(int32(7.5 * tps)), 0, 0}, 6, [3]float32{7.5, 0, 0}, false},
		{"long", [3]uint8{0, rules.CDPic(int32(45 * tps)), 0}, 6, [3]float32{0, 45, 0}, false},
		{"locked", [3]uint8{0, 0, rules.CDLocked}, 2, [3]float32{0, 0, 0}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := fxModel()
			me := hp(300, 300, 0)
			me.Char, me.CD, me.Lvl = int8(kit.CharManager), c.cd, c.lvl
			m.Push(*picOf(1, me, hp(900, 900, 0)), nil, tickAt(1))
			f := m.Frame(tickAt(1))
			for k, s := range f.HUD.Slots {
				if math.Abs(float64(s.CD-c.want[k])) > 0.11 {
					t.Errorf("slot %d shows %.1f s, want %.1f", k+1, s.CD, c.want[k])
				}
				if s.Name != kit.Get(kit.CharManager).Ab[k].Name {
					t.Errorf("slot %d named %q", k+1, s.Name)
				}
			}
			if f.HUD.Slots[2].Locked != c.locked {
				t.Errorf("slot 3 locked %v, want %v", f.HUD.Slots[2].Locked, c.locked)
			}
		})
	}
}

// TestHeldOwnIsDrawnWherePictured: on a forced move or under a control
// that stops walking, the own 社畜 is drawn exactly where the newest
// picture puts it, every picture (no prediction, no ease behind a dash).
func TestHeldOwnIsDrawnWherePictured(t *testing.T) {
	cases := []struct {
		name   string
		flags  uint8
		status uint32
	}{
		{"dash", rules.HeroForced, 0},
		{"stun", 0, StatusStun},
		{"root", 0, StatusRoot},
		{"taunt", 0, StatusTaunt},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := fxModel()
			for tk := range 20 {
				me := hp(int16(100+10*tk), 300, 0) // 600 px/s, as a dash
				me.Flags, me.Status = c.flags, c.status
				now := tickAt(uint32(tk))
				m.Push(*picOf(uint32(tk), me, hp(900, 900, 0)), nil, now)
				m.Held(0, false) // east, the keys still held
				f := m.Frame(now)
				if f.Own < 0 {
					t.Fatal("own 社畜 not drawn")
				}
				if u := f.Units[f.Own]; u.X != float64(me.X) || u.Y != float64(me.Y) {
					t.Fatalf("tick %d: drawn at (%.2f, %.2f), pictured at (%d, %d)", tk, u.X, u.Y, me.X, me.Y)
				}
			}
		})
	}
}

// TestFallOnlyInAnHQEnding: the loser's 總公司 collapses (Fall > 0, growing
// with the render clock) only in an Ending by a 總公司's fall.
func TestFallOnlyInAnHQEnding(t *testing.T) {
	for _, reason := range []uint8{rules.EndHQ, rules.EndLights} {
		m := fxModel()
		var last float32
		for tk := range 120 {
			p := picOf(uint32(tk), hp(300, 300, 0), hp(900, 900, 0))
			p.Phase, p.End = rules.PhaseEnding, reason<<2|uint8(world.TeamRed)
			m.Push(*p, nil, tickAt(uint32(tk)))
			f := m.Frame(tickAt(uint32(tk)))
			red, blue := f.Bldg[world.HQ(world.TeamRed)].Fall, f.Bldg[world.HQ(world.TeamBlue)].Fall
			if blue != 0 {
				t.Fatalf("reason %d: the winner's 總公司 falls (%v)", reason, blue)
			}
			if reason != rules.EndHQ {
				if red != 0 {
					t.Fatalf("reason %d: a 總公司 falls without falling (%v)", reason, red)
				}
				continue
			}
			if f.End != nil && (red <= 0 || red < last) {
				t.Fatalf("tick %d: Fall %v after %v", tk, red, last)
			}
			last = red
		}
		if reason == rules.EndHQ && last < 1.5 {
			t.Errorf("after 2 s of Ending the collapse is at %.2f s", last)
		}
	}
}

// TestASeizedOwnIsStillPredicted: a seize stops only the normal attack
// (design.md), so the keys still walk and the own 社畜 is drawn ahead of
// the picture as when free, not held where pictured.
func TestASeizedOwnIsStillPredicted(t *testing.T) {
	for _, c := range []struct {
		name   string
		status uint32
	}{{"free", 0}, {"seized", StatusSeize}} {
		m := fxModel()
		ahead := false
		for tk := range 30 {
			me := hp(int16(100+tk), 300, 0) // walking east, about 60 px/s
			me.Status = c.status
			now := tickAt(uint32(tk))
			m.Push(*picOf(uint32(tk), me, hp(900, 900, 0)), nil, now)
			m.Held(0, false)
			f := m.Frame(now + tickAt(1)/2)
			if f.Own >= 0 && f.Units[f.Own].X != float64(me.X) {
				ahead = true
			}
		}
		if !ahead {
			t.Errorf("%s: always drawn exactly where pictured, not predicted", c.name)
		}
	}
}
