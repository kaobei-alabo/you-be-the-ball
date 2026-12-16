//go:build balance

package sim

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The siege part of the balance bench: one 社畜 and one wave against each
// building tier, three attackers at a 總公司, and what each support gives.

// siegeKeys walks h at the box until it is in reach, holding attack and
// (if abil) every ability key on even ticks.
func siegeKeys(s *State, h *Hero, box world.Box, tick int, abil bool) Keys {
	k := KeyAttack
	if boxDist(h.Body.Pos(), box) > s.reach(h)-2 {
		k |= keysOf(dirToward(h.Body.Pos(), boxCentre(box)))
	}
	if abil && tick%2 == 0 {
		k |= KeyAb1 | KeyAb2 | KeyAb3
	}
	return k
}

// takeTier is one blue 社畜 at lvl and one blue wave (spawned beside it)
// against red's 中路 building of tier (the ones before it fallen, so it
// can be damaged; no red 社畜, no other wave), from 10:00: the seconds it
// took to fall, or -1 with the share of its health left after 120 s or
// when the 社畜 fell.
func takeTier(t *testing.T, c kit.CharID, tier world.Tier, lvl int, abil bool) (float64, float64) {
	s := fightT(t, 10*60, c, kit.CharSecretary)
	if c == kit.CharSecretary {
		s = fightT(t, 10*60, c, kit.CharHR)
	}
	s.noRegen = false
	i := bldgOf(t, world.TeamRed, tier, world.LaneMid)
	if tier == world.TierHQ {
		i = world.HQ(world.TeamRed)
	}
	for j, b := range world.Get().Buildings {
		if b.Team == world.TeamRed && (b.Lane == world.LaneMid || b.Tier == world.TierHQ) && b.Tier < tier {
			s.Bldg[j].Fallen, s.Bldg[j].HP = true, 0
		}
	}
	s.unlocks()
	s.leavePlay(&s.Heroes[1])
	s.Space.Despawn(&s.Heroes[1].Body)
	s.Heroes[1].Dead, s.Heroes[1].Respawn = true, 1<<30
	levelT(s, 0, lvl)
	door := beside(t, s, i, 120)
	teleport(s, 0, door)
	for k, slot := range minionFormation {
		p := s.Space.PlaceNear(world.LayerMinionLane, world.FootOf(slot), px(door, float64(30*k-30), 30), door)
		s.AddMinion(world.TeamBlue, world.LaneMid, slot, p)
	}
	box := world.Get().Buildings[i].Box
	h := &s.Heroes[0]
	for tick := 0; tick < 120*TPS; tick++ {
		if !h.inPlay() {
			return -1, share(s.Bldg[i].HP, s.Bldg[i].MaxHP)
		}
		noRush(s, 0)
		stepT(t, s, [6]Keys{siegeKeys(s, h, box, tick, abil)})
		if s.Bldg[i].Fallen || s.Phase != PhaseFight {
			return float64(tick+1) / TPS, 0
		}
	}
	return -1, share(s.Bldg[i].HP, s.Bldg[i].MaxHP)
}

// TestBalanceBuildingTiers is the time each 社畜 takes to take each tier
// with one wave, at levels 4 and 8, with abilities.
func TestBalanceBuildingTiers(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("one 社畜 + one wave against red's 中路 營業所 / 分公司 / 總公司 from 10:00, abilities on:\n" +
		"seconds to fall, or the health share left (after 120 s, or when the 社畜 fell)\n")
	tiers := []world.Tier{world.TierOffice, world.TierBranch, world.TierHQ}
	for _, c := range allChars() {
		fmt.Fprintf(&sb, "%-8s", kit.Get(c).Name)
		for _, lvl := range []int{4, 8} {
			fmt.Fprintf(&sb, "  L%d", lvl)
			for _, tier := range tiers {
				secs, left := takeTier(t, c, tier, lvl, true)
				if secs >= 0 {
					fmt.Fprintf(&sb, " %6.1fs", secs)
				} else {
					fmt.Fprintf(&sb, " %6.0f%%", left*100)
				}
			}
		}
		sb.WriteString("\n")
	}
	t.Log("\n" + sb.String())
}

// pushHQ: three blue 社畜 at lvl at the red 總公司's door with both
// teams' waves running and red's 中路 營業所 and 分公司 fallen (so it can
// be damaged before 15:00); red's 社畜 are kept off the map. A blue 社畜
// that wanders more than 400 px off is put back at the door (generous to
// the attackers). It returns the 總公司's health left after secs, or the
// second it fell.
func pushHQ(t *testing.T, start kit.Sec, picks []kit.CharID, lvl int, abil bool, secs int) (float64, float64) {
	all := []kit.CharID{picks[0], 0, picks[1], 0, picks[2], 0}
	n := 0
	for c := range kit.CharID(kit.NChars) {
		if c != picks[0] && c != picks[1] && c != picks[2] && n < 3 {
			all[2*n+1] = c
			n++
		}
	}
	s := fightT(t, start, all...)
	s.noWaves, s.noRegen = false, false
	hq := world.HQ(world.TeamRed)
	for i, b := range world.Get().Buildings {
		if b.Team == world.TeamRed && b.Lane == world.LaneMid && b.Tier != world.TierHQ {
			s.Bldg[i].Fallen, s.Bldg[i].HP = true, 0
		}
	}
	s.unlocks()
	for i := 1; i < 6; i += 2 {
		h := &s.Heroes[i]
		s.leavePlay(h)
		s.Space.Despawn(&h.Body)
		h.Dead, h.Respawn = true, 1<<30
	}
	door := beside(t, s, hq, 20)
	spots := []world.Pt{door, px(door, -30, 0), px(door, 30, 0)}
	for k := range 3 {
		levelT(s, 2*k, lvl)
		teleport(s, 2*k, s.Space.PlaceNear(world.LayerWalk, heroFoot, spots[k], door))
	}
	box := world.Get().Buildings[hq].Box
	for tick := 0; tick < secs*TPS; tick++ {
		var in [6]Keys
		for k := range 3 {
			if h := &s.Heroes[2*k]; h.inPlay() {
				in[2*k] = siegeKeys(s, h, box, tick, abil)
			}
		}
		stepT(t, s, in)
		if s.Bldg[hq].Fallen || s.Phase != PhaseFight {
			return 0, float64(tick+1) / TPS
		}
		for k := range 3 {
			if h := &s.Heroes[2*k]; h.inPlay() && boxDist(h.Body.Pos(), box) > 400 {
				teleport(s, 2*k, s.Space.PlaceNear(world.LayerWalk, heroFoot, spots[k], door))
			}
		}
	}
	return s.Bldg[hq].HP, -1
}

// hqTrios are the attacking teams of TestBalanceHQPush: melee, tanks,
// marksmen and mages, and the rest.
var hqTrios = [][]kit.CharID{
	{gen, itn, sal}, {mgr, svc, aud}, {eng, acc, mkt}, {dsg, lgl, hr}, {pm, sec, eng},
}

// TestBalanceHQPush is the 總公司 table of question 14: each trio at levels
// 6 and 8, from 10:00 and from 15:00, with and without abilities: the
// second the 總公司 fell, or its health left after 300 s.
func TestBalanceHQPush(t *testing.T) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "waves walk out %v px from the door: three attackers with their waves at red's 總公司 (中路 open), no defenders\n", WaveShift)
	sb.WriteString("trio                lvl  from    attacks only     with abilities\n")
	for _, picks := range hqTrios {
		name := kit.Get(picks[0]).Name + " " + kit.Get(picks[1]).Name + " " + kit.Get(picks[2]).Name
		for _, lvl := range []int{6, 8} {
			for _, start := range []kit.Sec{10 * 60, LastTrain} {
				fmt.Fprintf(&sb, "%-18s  L%d  %5s", name, lvl, clockText(start))
				for _, abil := range []bool{false, true} {
					hp, fell := pushHQ(t, start, picks, lvl, abil, 300)
					if fell >= 0 {
						fmt.Fprintf(&sb, "  fell %6.1f s  ", fell)
					} else {
						fmt.Fprintf(&sb, "  %4.0f HP left  ", hp)
					}
				}
				sb.WriteString("\n")
			}
		}
	}
	t.Log("\n" + sb.String())
}

// clockText is a match time as m:ss.
func clockText(s kit.Sec) string { return fmt.Sprintf("%d:%02d", int(s)/60, int(s)%60) }

// supportOutput is what a support at lvl gives an allied 業務 80 px away
// who takes 40 damage a second for 30 s (kept alive): health restored to
// him (her Stats.Healing, auras included) and shield HP put on him.
func supportOutput(t *testing.T, c kit.CharID, lvl int) (float64, float64) {
	s := sceneT(t, []kit.CharID{c, kit.CharService, kit.CharSales, kit.CharGeneral}, at(0, 0), at(300, 0), at(80, 0))
	levelT(s, 0, lvl)
	ally := &s.Heroes[2]
	shield, last := 0.0, 0.0
	for tick := 0; tick < 30*TPS; tick++ {
		if tick%TPS == TPS/2 { // half a second off the casts, so a new shield is seen whole
			s.queueHit(Hit{From: 99, Seat: -1, Team: world.TeamRed, To: ally.ID, Dmg: 40, Kind: HitMinion})
		}
		ally.HP = max(ally.HP, 200)
		k := Keys(0)
		if tick%2 == 0 {
			k = KeyAb1 | KeyAb2 | KeyAb3
		}
		stepT(t, s, [6]Keys{k})
		if sh := ally.St.shield(); sh > last {
			shield += sh - last
		}
		last = ally.St.shield()
	}
	return s.Heroes[0].Stats.Healing, shield
}

// TestBalanceSupportOutput: the healing and shielding each support (and
// 主管, the one shield) gives in 30 s at levels 1, 4 and 8.
func TestBalanceSupportOutput(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("30 s beside an ally taking 40 damage a second, every ability pressed: healing / shield given\n")
	for _, c := range []kit.CharID{hr, pm, sec, mgr} {
		fmt.Fprintf(&sb, "%-8s", kit.Get(c).Name)
		for _, lvl := range []int{1, 4, 8} {
			heal, sh := supportOutput(t, c, lvl)
			fmt.Fprintf(&sb, "  L%d %6.0f / %5.0f", lvl, heal, sh)
		}
		sb.WriteString("\n")
	}
	t.Log("\n" + sb.String())
}
