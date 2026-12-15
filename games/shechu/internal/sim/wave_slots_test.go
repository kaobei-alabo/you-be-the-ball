package sim

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Where the waves appear (architecture question 14, map.md section 5):
// away from the 總公司 box by the smallest distance that keeps every fresh
// wave out of the reach of anyone standing at the box, so attackers there
// hit the 總公司 and not each new wave.

// longestReach is the longest attack reach any 社畜 can have: its kit
// reach plus the biggest reach buff of its own rows (工程師's 通宵加班:
// 160 + 30 = 190, design.md's "longest buffed 社畜 reach").
func longestReach() float64 {
	r := 0.0
	for i := range kit.All() {
		c := &kit.All()[i]
		buff := 0.0
		for k := range c.Ab {
			for _, e := range c.Ab[k].Self {
				if e.Op == kit.OpReach {
					buff = max(buff, e.Base)
				}
			}
		}
		r = max(r, c.Atk.Reach+buff)
	}
	return r
}

// standsAt is every free 社畜 point (every 2 px) within 4 px of touching
// team t's 總公司 box: where an attacker standing at it may be.
func standsAt(s *State, t world.Team) []world.Pt {
	b := world.Get().Buildings[world.HQ(t)].Box
	touch := float64(heroFoot.HW)/world.Sub + 4
	var out []world.Pt
	for y := b.Y0 - 40*world.Sub; y <= b.Y1+40*world.Sub; y += 2 * world.Sub {
		for x := b.X0 - 40*world.Sub; x <= b.X1+40*world.Sub; x += 2 * world.Sub {
			p := world.Pt{X: x, Y: y}
			if d := boxDist(p, b); d > 0 && d <= touch && s.Space.Free(world.LayerWalk, heroFoot, p) {
				out = append(out, p)
			}
		}
	}
	return out
}

// nearestSlot is how near a fresh wave of team t comes to any stand at
// its 總公司, with the slots slots.
func nearestSlot(stands []world.Pt, slots [3][3]world.Pt) float64 {
	d := math.Inf(1)
	for _, p := range stands {
		for _, lane := range slots {
			for _, q := range lane {
				d = min(d, world.DistPx(p, q))
			}
		}
	}
	return d
}

// slotsMoved is the wave slots moved shift px further along each lane
// (blue's measured, red's their twins): for asking whether a smaller
// shift would do.
func slotsMoved(shift float64) (out [2][3][3]world.Pt) {
	w := world.Get()
	for l := range w.Lanes {
		ln := &w.Lanes[l]
		for k, p := range w.WaveSlots[world.TeamBlue][l] {
			d, off := ln.Project(p)
			out[world.TeamBlue][l][k] = ln.Offset(d+shift, off)
		}
	}
	for l := range w.Lanes {
		for k := range out[world.TeamBlue][l] {
			out[world.TeamRed][twinLane(int8(l))][k] = out[world.TeamBlue][l][k].Mirror()
		}
	}
	return out
}

// TestWavesAppearOutOfReach: with WaveShift every wave slot of both teams
// is out of the longest reach (190 px) of every point at its 總公司, and
// WaveShift is the smallest whole number of px for which that holds; every
// slot is free minion ground on its lane, and red's are blue's twins.
func TestWavesAppearOutOfReach(t *testing.T) {
	s := newT(2, 1)
	r := longestReach()
	if r != 190 {
		t.Fatalf("the longest reach is %v, want 190", r)
	}
	for team := range world.Team(2) {
		stands := standsAt(s, team)
		if len(stands) < 50 {
			t.Fatalf("team %d: only %d stands", team, len(stands))
		}
		if d := nearestSlot(stands, WaveSlots()[team]); d <= r {
			t.Errorf("team %d: a fresh wave appears %.1f px from a 社畜 at its 總公司, within %v", team, d, r)
		}
		if d := nearestSlot(stands, slotsMoved(-1)[team]); d > r {
			t.Errorf("team %d: %v px would do (%.1f px clear): WaveShift is not the smallest", team, WaveShift-1, d)
		}
		before := nearestSlot(stands, slotsMoved(-WaveShift)[team])
		t.Logf("team %d: nearest fresh wave to a stand %.1f px (was %.1f px at M1's slots)", team, nearestSlot(stands, WaveSlots()[team]), before)
	}
	w := world.Get()
	for team := range world.Team(2) {
		for l := range int8(3) {
			for k, p := range WaveSlots()[team][l] {
				f := world.FootOf(minionFormation[k])
				if !s.Space.Free(world.LayerMinionLane, f, p) {
					t.Errorf("team %d lane %d slot %d at %v is not free minion ground", team, l, k, p)
				}
				ln := &w.Lanes[l]
				q := p
				if team == world.TeamRed {
					ln, q = &w.Lanes[twinLane(l)], p.Mirror()
				}
				if _, off := ln.Project(q); math.Abs(off) > 21 {
					t.Errorf("team %d lane %d slot %d: %.1f px off its lane line", team, l, k, off)
				}
				if team == world.TeamRed && p != WaveSlots()[world.TeamBlue][twinLane(l)][k].Mirror() {
					t.Errorf("lane %d slot %d: red's is not blue's twin", l, k)
				}
			}
		}
	}
}
