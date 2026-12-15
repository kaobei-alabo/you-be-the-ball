package view

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The M4 units: the 董事長立牌 drawn from its zone record, and the cast
// clip on a press, on the host's screen and on a guest's that skips
// pictures.

// decoyPic is a 1v1 fight picture of tick with seat 1's 秘書 and, when hp
// > 0, her decoy at (x, y).
func decoyPic(tick uint32, x, y int16, hp int16) *rules.Picture {
	me, sec := hp0(300, 300), hp0(700, 300)
	sec.Char = int8(kit.CharSecretary)
	p := picOf(tick, me, sec)
	if hp > 0 {
		p.Zones = []rules.ZonePic{{Kind: rules.ZoneKindDecoy, Owner: 1, X: x, Y: y, Left: 50, HP: hp}}
	}
	return p
}

func hp0(x, y int16) rules.HeroPic { return hp(x, y, 0) }

// unitOf is the frame's unit with id, or nil.
func unitOf(f *Frame, id uint16) *Unit {
	for i := range f.Units {
		if f.Units[i].ID == id {
			return &f.Units[i]
		}
	}
	return nil
}

// TestTheDecoyIsDrawnAsAUnit: a decoy zone record becomes a unit of kind
// KindDecoy in its owner's team, standing toward the camera where pictured,
// its bar out of the most health seen; a new one set elsewhere snaps there
// (never slides), and one gone leaves no corpse. Host (a picture a tick)
// and a guest that gets every third picture show the same.
func TestTheDecoyIsDrawnAsAUnit(t *testing.T) {
	for _, every := range []uint32{1, 3} {
		m := fxModel()
		id := decoyID(world.TeamRed) // seat 1 is red in teams2
		var at []float64             // the decoy's x as drawn, frame by frame from tick 20
		var hpSeen, maxSeen int32
		gone := false
		for tk := uint32(0); tk < 120; tk++ {
			x, hp := int16(600), int16(400)
			switch {
			case tk < 10:
				hp = 0 // not set yet
			case tk >= 30 && tk < 60:
				hp = 250 // hurt
			case tk >= 60 && tk < 90:
				x, hp = 200, 400 // a new one, far off
			case tk >= 90:
				hp = 0 // fallen
			}
			if (tk+1)%every != 0 {
				continue
			}
			m.Push(*decoyPic(tk, x, 300, hp), nil, tickAt(tk))
			f := m.Frame(tickAt(tk))
			u := unitOf(f, id)
			if f.R >= 100 && u != nil {
				gone = true
			}
			if u == nil {
				continue
			}
			if u.Kind != world.KindDecoy || u.Team != world.TeamRed || u.Down || absf(u.Yaw-3*math.Pi/2) > 1e-5 {
				t.Fatalf("every %d tick %d: decoy drawn as %+v", every, tk, *u)
			}
			if u.X != 600 && u.X != 200 || u.Y != 300 {
				t.Errorf("every %d tick %d: the decoy is drawn at (%.1f, %.1f), not at one of its two places", every, tk, u.X, u.Y)
			}
			at = append(at, u.X)
			hpSeen, maxSeen = u.HP, max(maxSeen, u.MaxHP)
			if f.R > 45 && f.R < 55 && (u.HP != 250 || u.MaxHP != 400) {
				t.Errorf("every %d: a hurt decoy shows %d of %d, want 250 of 400", every, u.HP, u.MaxHP)
			}
		}
		if len(at) == 0 || maxSeen != 400 || hpSeen != 400 {
			t.Errorf("every %d: decoy drawn in %d frames, last %d of %d", every, len(at), hpSeen, maxSeen)
		}
		if gone {
			t.Errorf("every %d: the fallen decoy is still drawn (no corpse: it has no die clip)", every)
		}
	}
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// TestAPressPlaysTheCastClip: a 社畜 whose EvCast has played raises its
// hand (the cast clip from 0) for CastClipSecs, then walks or stands again;
// a swing pictured after the press plays over it. A guest that skips
// pictures plays the clip too, from the newest picture's tick.
func TestAPressPlaysTheCastClip(t *testing.T) {
	for _, every := range []int{1, 3} {
		m := fxModel()
		var evs []rules.Event
		cast, after := 0, 0
		maxT := float32(0)
		for tk := range 150 {
			if tk == 40 {
				evs = append(evs, rules.Event{K: rules.EvCast, A: 2, B: 1, X: 360, Y: 300, N: int16(AbilityID(kit.CharSecretary, 0))})
			}
			if (tk+1)%every != 0 {
				continue
			}
			me, foe := hp0(300, 300), hp0(360, 300)
			foe.Char = int8(kit.CharSecretary)
			m.Push(*picOf(uint32(tk), me, foe), evs, tickAt(uint32(tk)))
			evs = evs[:0]
			f := m.Frame(tickAt(uint32(tk)))
			u := unitOf(f, 2)
			if u == nil {
				continue
			}
			switch {
			case u.Clip == clipCast:
				cast++
				maxT = max(maxT, u.ClipT)
				if f.R < 40 {
					t.Errorf("every %d: the cast clip plays at render tick %.1f, before the press", every, f.R)
				}
			case f.R > 40+CastClipSecs*tps+1:
				after++
			}
		}
		if want := int(CastClipSecs*tps) / every; cast < want-2 || maxT > CastClipSecs {
			t.Errorf("every %d: the cast clip played %d frames (want about %d), up to %.2f s", every, cast, want, maxT)
		}
		if after == 0 {
			t.Errorf("every %d: the cast clip never ended", every)
		}
	}
}

// TestASwingAfterThePressWins: an attack pictured after the press plays
// the attack clip, not the cast clip.
func TestASwingAfterThePressWins(t *testing.T) {
	m := fxModel()
	m.castAt[1] = 40
	us := []Unit{{ID: 2, Kind: world.KindHero, Clip: clipAttack, ClipT: 0.1},
		{ID: 1, Kind: world.KindHero, Clip: clipWalk, ClipT: 3}}
	m.castAt[0] = 40
	m.castClips(us, 40+0.3*tps)
	if us[0].Clip != clipAttack {
		t.Errorf("a swing begun 0.1 s ago, after a press 0.3 s ago, plays %q", us[0].Clip)
	}
	if us[1].Clip != clipCast || absf(us[1].ClipT-0.3) > 1e-4 {
		t.Errorf("a walk 0.3 s after the press plays %q at %.2f, want the cast clip at 0.3", us[1].Clip, us[1].ClipT)
	}
}
