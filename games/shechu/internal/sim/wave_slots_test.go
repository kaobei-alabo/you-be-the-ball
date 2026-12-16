package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Where the waves stop being on their way out (map.md section 5): a wave
// appears at its 總公司's door and walks out WaveShift px to its clear
// line, the smallest distance that puts every minion that has just become
// targetable out of the reach of anyone standing at the box, so attackers
// there hit the 總公司 and not each new wave.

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

// slotsMoved is the clear spots moved shift px further along each lane
// (blue's measured, red's their twins): for asking whether a smaller
// shift would do.
func slotsMoved(shift float64) (out [2][3][3]world.Pt) {
	w := world.Get()
	for l := range w.Lanes {
		ln := &w.Lanes[l]
		for k, p := range w.ClearSlots[world.TeamBlue][l] {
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

// TestWavesClearOutOfReach: every clear spot of both teams is out of the
// longest reach (190 px) of every point at its 總公司, and WaveShift is
// the smallest whole number of px for which that holds; every clear spot
// is free minion ground on its lane, and red's are blue's twins.
func TestWavesClearOutOfReach(t *testing.T) {
	s := newT(2, 1)
	r := longestReach()
	if r != 190 {
		t.Fatalf("the longest reach is %v, want 190", r)
	}
	clear := world.Get().ClearSlots
	for team := range world.Team(2) {
		stands := standsAt(s, team)
		if len(stands) < 50 {
			t.Fatalf("team %d: only %d stands", team, len(stands))
		}
		if d := nearestSlot(stands, clear[team]); d <= r {
			t.Errorf("team %d: a wave clears %.1f px from a 社畜 at its 總公司, within %v", team, d, r)
		}
		if d := nearestSlot(stands, slotsMoved(-1)[team]); d > r {
			t.Errorf("team %d: %v px would do (%.1f px clear): WaveShift is not the smallest", team, WaveShift-1, d)
		}
		t.Logf("team %d: nearest clear spot to a stand %.1f px; nearest door %.1f px", team, nearestSlot(stands, clear[team]), nearestSlot(stands, WaveSlots()[team]))
	}
	w := world.Get()
	for team := range world.Team(2) {
		for l := range int8(3) {
			for k, p := range clear[team][l] {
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
				if team == world.TeamRed && p != clear[world.TeamBlue][twinLane(l)][k].Mirror() {
					t.Errorf("lane %d slot %d: red's is not blue's twin", l, k)
				}
			}
		}
	}
}

// TestWavesBecomeOrdinaryOutOfReach: with the waves running and nobody
// moving, every minion of the first three waves of both teams is on its
// way out from its door until it becomes ordinary, and where it stands on
// that tick (not where the formation says it should) is out of the
// longest reach of every stand at its 總公司; it never goes back.
func TestWavesBecomeOrdinaryOutOfReach(t *testing.T) {
	s := idleT(t, 2, Config{Seed: 1})
	r := longestReach()
	stands := [2][]world.Pt{standsAt(s, world.TeamBlue), standsAt(s, world.TeamRed)}
	was := map[UnitID]bool{}
	cleared, worst := 0, math.Inf(1)
	var outTicks []int32
	born := map[UnitID]int32{}
	for s.Clock < Ticks(FirstWave)+3*Ticks(WavePeriodStd) {
		stepT(t, s, [6]Keys{})
		for i := range s.Minions {
			m := &s.Minions[i]
			out, seen := was[m.ID]
			switch {
			case !seen:
				born[m.ID] = s.Clock
				if !m.Out {
					t.Fatalf("minion %d appeared ordinary", m.ID)
				}
			case out && !m.Out:
				cleared++
				outTicks = append(outTicks, s.Clock-born[m.ID])
				for _, p := range stands[m.Team] {
					d := world.DistPx(p, m.Body.Pos())
					worst = min(worst, d)
					if d <= r {
						t.Errorf("minion %d became ordinary %.1f px from a stand at its 總公司", m.ID, d)
						break
					}
				}
				if !s.live(m.ID) {
					t.Errorf("minion %d is ordinary but not live", m.ID)
				}
			case !out && m.Out:
				t.Fatalf("minion %d went back to being on its way out", m.ID)
			}
			was[m.ID] = m.Out
		}
	}
	if cleared != 3*18 {
		t.Errorf("%d minions became ordinary, want %d", cleared, 3*18)
	}
	slices.Sort(outTicks)
	if len(outTicks) > 0 {
		t.Logf("%d minions cleared, nearest to a stand %.1f px; on their way out %v to %v ticks", cleared, worst, outTicks[0], outTicks[len(outTicks)-1])
	}
}
