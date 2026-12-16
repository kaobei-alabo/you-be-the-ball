package sim

import (
	"math"
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Waves, the minion target rule and lane steering (map.md section 5,
// architecture 4.4 and 4.9).
//
// Every rule here is worked out in the blue frame: a red minion's point,
// its lane and the points it looks at are turned half round first (its
// lane becomes the twin lane, walked from the blue end like a blue
// minion's), and its step is turned back at the end. A red minion and its
// blue twin therefore run the very same float sums on the very same
// numbers, and an unattended map stays an exact mirror (TestNobodyMoves),
// whatever the rounding of the lane maths.

// waves is step 2 of 4.3 for minions: at 0:10 and every WavePeriod after,
// each 總公司 sends 2 派遣人員 + 1 工讀生 down each of its lanes from its
// door (world.WaveSlots), the 派遣人員 first, each on its way out until it
// reaches its clear line (walkedOut). A team at MinionCap on a lane gets
// only the minions that fit (MinionsOn, which counts minions on their way
// out too, is counted before each one); the twins of one slot share a
// pair of ids whether or not both spawn.
func (s *State) waves() {
	first, period := Ticks(FirstWave), Ticks(s.wavePeriod())
	if s.noWaves || s.Clock < first || (s.Clock-first)%period != 0 {
		return
	}
	slots := WaveSlots()
	for lane := range int8(3) {
		twin := twinLane(lane)
		for slot, k := range minionFormation {
			n := s.pairs
			s.pairs++
			if s.MinionsOn(world.TeamBlue, lane) < MinionCap {
				s.addLeaving(world.TeamBlue, lane, k, slots[world.TeamBlue][lane][slot], n)
			}
			if s.MinionsOn(world.TeamRed, twin) < MinionCap {
				s.addLeaving(world.TeamRed, twin, k, slots[world.TeamRed][twin][slot], n)
			}
		}
	}
	s.emit(Event{K: EvWave, N: int16(min((s.Clock-first)/period+1, math.MaxInt16))})
}

// WaveSlots is where each wave appears: world.WaveSlots, the door spots
// just outside each 總公司 box (map.md section 5), where world.Check, its
// foot checks and mapcheck's picture cover them too.
func WaveSlots() [2][3][3]world.Pt { return world.Get().WaveSlots }

// NextWave is how many ticks until the next wave leaves (Picture.WaveIn);
// 0 outside the fight.
func (s *State) NextWave() int32 {
	if s.Phase != PhaseFight {
		return 0
	}
	first, period := Ticks(FirstWave), Ticks(s.wavePeriod())
	if s.Clock < first {
		return first - s.Clock
	}
	return period - (s.Clock-first)%period
}

// wavePeriod is the time between waves: the 節奏 option's, or the
// standard 20 s when the match was not given one (tests).
func (s *State) wavePeriod() kit.Sec {
	if s.Cfg.WavePeriod > 0 {
		return s.Cfg.WavePeriod
	}
	return WavePeriodStd
}

// fwd is p as the blue frame sees it for a unit of team t: blue's as it
// is, red's turned half round.
func fwd(t world.Team, p world.Pt) world.Pt {
	if t == world.TeamRed {
		return p.Mirror()
	}
	return p
}

// fwdLane is the lane a minion walks, in the blue frame: blue's own, the
// twin of red's (walked from the blue end in both cases).
func fwdLane(m *Minion) *world.Lane {
	l := m.Lane
	if m.Team == world.TeamRed {
		l = twinLane(l)
	}
	return &world.Get().Lanes[l]
}

// minionTargets is step 5 of 4.3 before the strikes: every minion's
// Core.Target by the lane rule (minionTarget).
func (s *State) minionTargets() {
	for i := range s.Minions {
		if m := &s.Minions[i]; m.inPlay() {
			m.Target = s.minionTarget(m)
		} else if m.Out {
			m.Target = 0 // on its way out it walks and fights nobody
		}
	}
}

// minionTarget is what minion m goes for (map.md section 5): it keeps a
// unit it is fighting while that stays a fair target and in reach; else
// the nearest enemy minion or 社畜 within MinionAggroR whose point is
// within MinionLaneR of the lane's centreline (ties as every search:
// distance, HP share, kind, then seat or spawn pair, never the team);
// else the next standing enemy building of its lane, 營業所, 分公司, then
// 總公司. A minion under 很高興為您服務's aggro goes for its caster. The
// decoy counts as a 社畜. Buildings of other lanes and neutral creatures
// are never its business.
func (s *State) minionTarget(m *Minion) UnitID {
	at := m.Body.Pos()
	if i := m.St.find(SKAggro); i >= 0 && s.live(m.St.A[i].Src) {
		return m.St.A[i].Src // 很高興為您服務: it goes for her, wherever she is
	}
	if m.Target != 0 && s.minionMayFight(m, m.Target) && s.distTo(m.Target, at) <= minionStats[m.BK].Reach {
		return m.Target
	}
	var p pick
	foe := enemy(m.Team)
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if h.Team == foe && h.inPlay() && h.HP > 0 && s.inCorridor(m, h.Body.Pos()) {
			p.offer(cand{id: h.ID, d: world.DistPx(at, h.Body.Pos()), hp: share(h.HP, h.MaxHP), index: uint32(i)})
		}
	}
	if d := &s.Decoy[foe]; d.Body.Live() && d.HP > 0 && s.inCorridor(m, d.Body.Pos()) {
		p.offer(cand{id: d.ID, d: world.DistPx(at, d.Body.Pos()), hp: share(d.HP, d.MaxHP), index: MaxSeats})
	}
	for i := range s.Minions {
		o := &s.Minions[i]
		if o.Team == foe && o.inPlay() && s.inCorridor(m, o.Body.Pos()) {
			p.offer(cand{id: o.ID, d: world.DistPx(at, o.Body.Pos()), hp: share(o.HP, o.MaxHP), rank: 1, index: o.Spawn})
		}
	}
	if p.ok {
		return p.id()
	}
	return s.laneBuilding(m)
}

// minionMayFight is whether unit id is still a fair unit target for m:
// alive, an enemy 社畜, decoy or minion, within reach of the rule.
func (s *State) minionMayFight(m *Minion, id UnitID) bool {
	if _, isBldg := bldgIndex(id); isBldg || !s.live(id) || s.teamOf(id) != enemy(m.Team) {
		return false
	}
	p, _ := s.pointOf(id, m.Body.Pos())
	return s.inCorridor(m, p)
}

// inCorridor is whether a unit standing at p may be m's target: within
// MinionAggroR of m and within MinionLaneR of m's lane line, so a 工讀生
// may shoot into an alley mouth but nobody is chased into the jungle; and
// within m's reach of somewhere m may stand: on minion ground (a plaza, the
// band), or no farther off the line than the band lets it steer plus its
// reach. A 派遣人員 therefore never stands at a curb swinging at a 社畜 it
// cannot reach (one 100-140 px off the line in an alley mouth); the
// 工讀生 still throws at it.
func (s *State) inCorridor(m *Minion, p world.Pt) bool {
	if world.DistPx(m.Body.Pos(), p) > MinionAggroR {
		return false
	}
	ln, q := fwdLane(m), fwd(m.Team, p)
	d, off := ln.Project(q)
	if math.Abs(off) > MinionLaneR {
		return false
	}
	f := world.FootOf(m.BK)
	return math.Abs(off) <= ln.SteerOff(d, f)+minionStats[m.BK].Reach || s.Space.Free(world.LayerMinionLane, f, q)
}

// laneBuilding is the next standing enemy building on m's lane: its
// 營業所, then its 分公司, then the 總公司 (0 once all have fallen, which
// ends the match). The unlock order makes each of them damageable by the
// time it is next.
func (s *State) laneBuilding(m *Minion) UnitID {
	for _, i := range laneBldgs()[enemy(m.Team)][m.Lane] {
		if !s.Bldg[i].Fallen {
			return BldgID(i)
		}
	}
	return 0
}

// laneBldgs is each team's buildings on each lane in the order its
// enemy's minions meet them: 營業所, 分公司, 總公司. Worked out once.
var laneBldgs = sync.OnceValue(func() (out [2][3][3]int) {
	w := world.Get()
	for i, b := range w.Buildings {
		switch {
		case b.Team > world.TeamRed:
		case b.Tier == world.TierHQ:
			for l := range out[b.Team] {
				out[b.Team][l][2] = i
			}
		default:
			out[b.Team][b.Lane][b.Tier] = i
		}
	}
	return out
})

// moveMinions is step 8 of 4.3 for minions, after the 社畜: one Slide on
// the MinionLane layer per live minion, its walk plus the soft separation
// from every other minion it overlaps. A minion on its way out and an
// ordinary one never push each other (so nothing shoves a wave leaving
// its door, nor does it shove anyone); the minions of one leaving wave
// still keep apart among themselves. Every walk and push is worked out
// from where the minions stood before any of them moved (s.snap), so the
// order of the moves changes nothing and twins stay twins; and a push goes
// through the same Slide as the walk, so it can never carry a minion out
// of its band or into a building.
func (s *State) moveMinions() {
	foot := world.FootOf(world.KindDispatch)
	s.snap = s.snap[:0]
	for i := range s.Minions {
		s.snap = append(s.snap, s.Minions[i].Body.Pos())
	}
	s.walks = s.walks[:0]
	for i := range s.Minions {
		m := &s.Minions[i]
		var step world.Pt
		if m.HP > 0 && m.Body.Live() && m.Forced.Left == 0 && !immobile(&m.Core) {
			var push world.Pt
			for j, q := range s.snap {
				if o := &s.Minions[j]; j != i && o.HP > 0 && o.Body.Live() && o.Out == m.Out {
					push = push.Add(phys.Push(foot, s.snap[i], foot, q))
				}
			}
			step = s.minionWalk(m).Add(phys.ClampPush(push))
		}
		s.walks = append(s.walks, step)
	}
	for i := range s.Minions {
		if m := &s.Minions[i]; m.HP > 0 && m.Body.Live() && !s.forcedMove(&m.Core) {
			s.moveMinion(m, s.walks[i])
			s.walkedOut(m)
		}
	}
}

// moveMinion slides m by step and sets its facing and walk pose; a swing
// being pictured plays out first.
func (s *State) moveMinion(m *Minion, step world.Pt) {
	at := m.Body.Pos()
	walked := false
	if step != (world.Pt{}) {
		after := s.Space.Slide(&m.Body, step, s.Tick)
		if walked = after != at; walked {
			m.Facing = uint8(dirToward(at, after))
		}
	}
	if m.Act != ActAttack || m.ActT <= 0 {
		m.Act = ActIdle
		if walked {
			m.Act = ActWalk
		}
	}
}
