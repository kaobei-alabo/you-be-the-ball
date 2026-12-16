package sim

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Minions as units (architecture 4.9): how one is added, how it strikes,
// what it is worth. Waves, lane steering and the target rule are the wave
// code's (wave.go); it builds on these.

// MinionStatsOf is the numbers of a minion kind at 0:00 (派遣人員 or
// 工讀生); it panics on any other kind.
func MinionStatsOf(k world.BodyKind) MinionStats {
	if k != world.KindDispatch && k != world.KindTemp {
		panic(fmt.Sprintf("sim: body kind %d is not a minion", k))
	}
	return minionStats[k]
}

// MinionGrow is the HP and damage factor of a minion spawned now: +6% per
// minute of match time (map.md section 5).
func (s *State) MinionGrow() float64 {
	return 1 + MinionGrowth*float64(s.Clock)/float64(60*TPS)
}

// AddMinions adds a mirror pair of minions of kind k (world.KindDispatch or
// world.KindTemp): blue's on lane at at, red's on the twin lane at the
// twin point (blue's 上路 mirrors onto red's 下路). The pair takes the next
// two ids, 64+2n for blue and 65+2n for red, so twins differ only in the
// team bit and minions stay in id order. Each is spawned through phys on
// the MinionLane layer (Spawn moves it to the nearest free point if at is
// taken) with its health grown for the clock. It returns both ids.
func (s *State) AddMinions(lane int8, k world.BodyKind, at world.Pt) (blue, red UnitID) {
	n := s.pairs
	s.pairs++
	blue = s.addMinion(world.TeamBlue, lane, k, at, n)
	red = s.addMinion(world.TeamRed, twinLane(lane), k, at.Mirror(), n)
	return blue, red
}

// AddMinion adds one minion of team t (tests and scripted scenes): it
// takes a pair of ids like AddMinions and leaves the twin's id unused.
func (s *State) AddMinion(t world.Team, lane int8, k world.BodyKind, at world.Pt) UnitID {
	n := s.pairs
	s.pairs++
	return s.addMinion(t, lane, k, at, n)
}

// addMinion spawns one minion with id pair n.
func (s *State) addMinion(t world.Team, lane int8, k world.BodyKind, at world.Pt, n uint32) UnitID {
	st := MinionStatsOf(k)
	id := IDMinion + UnitID(2*n) + UnitID(t)
	g := s.MinionGrow()
	s.Minions = append(s.Minions, Minion{Lane: lane, Grow: g})
	m := &s.Minions[len(s.Minions)-1]
	m.ID, m.Kind, m.BK, m.Team, m.Spawn = id, UnitMinion, k, t, n
	m.MaxHP = st.HP * g
	m.HP = m.MaxHP
	m.Facing = homeFacing[t]
	s.Space.Spawn(&m.Body, k, world.LayerMinionLane, at, s.Tick)
	_, m.Off = fwdLane(m).Project(fwd(t, m.Body.Pos())) // its slot's place beside the line
	return id
}

// addLeaving spawns one minion of a wave at its door, on its way out.
func (s *State) addLeaving(t world.Team, lane int8, k world.BodyKind, at world.Pt, n uint32) {
	s.addMinion(t, lane, k, at, n)
	s.Minions[len(s.Minions)-1].Out = true
}

// inPlay is whether a minion can be aimed at and acted on: alive, on the
// map, and not on its way out of its 總公司.
func (m *Minion) inPlay() bool { return m.HP > 0 && m.Body.Live() && !m.Out }

// Leaving is whether m is still on its way out of its 總公司 (Minion.Out),
// for the picture.
func (m *Minion) Leaving() bool { return m.Out }

// walkedOut ends m's way out once it has walked to its clear line: its
// distance along its lane (in the blue frame, so twins clear on the same
// tick) is at least world.ClearD for its kind. From then on it is an
// ordinary minion for good.
func (s *State) walkedOut(m *Minion) {
	if !m.Out {
		return
	}
	if d, _ := fwdLane(m).Project(fwd(m.Team, m.Body.Pos())); d >= world.ClearD(m.BK) {
		m.Out = false
	}
}

// twinLane is the lane a thing on lane l mirrors onto: 上路 and 下路
// swap, 中路 is its own twin.
func twinLane(l int8) int8 {
	if l == world.LaneMid {
		return l
	}
	return world.LaneBot - l
}

// MinionsOn is how many live minions team t has on lane (for the cap),
// those on their way out included: the cap bounds how many there are.
func (s *State) MinionsOn(t world.Team, lane int8) int {
	n := 0
	for i := range s.Minions {
		if m := &s.Minions[i]; m.Team == t && m.Lane == lane && m.HP > 0 {
			n++
		}
	}
	return n
}

// minions is step 5 of 4.3: attack timers count down; the wave code picks
// every minion's Target (minionTargets, wave.go); each minion with a
// target in reach and its attack ready strikes it.
func (s *State) minions() {
	for i := range s.Minions {
		m := &s.Minions[i]
		if m.AtkT > 0 {
			m.AtkT--
		}
		if m.ActT > 0 {
			if m.ActT--; m.ActT == 0 && m.Act == ActAttack {
				m.Act = ActIdle
			}
		}
	}
	s.minionTargets()
	for i := range s.Minions {
		if m := &s.Minions[i]; m.Target != 0 && m.HP > 0 && !m.Out {
			s.MinionStrike(i, m.Target)
		}
	}
}

// MinionStrike is minion i attacking to: if its attack is ready and to is
// a live enemy in reach (centre to centre; a building from its box edge),
// a 派遣人員 hits at once and a 工讀生 throws a missile, for its damage
// grown by its Grow and its damage-dealt modifiers (本通電話將會錄音); a
// stunned minion does not strike; minion hits deal 100% to buildings. It reports
// whether it struck. The wave code may call it for a minion it moves too.
func (s *State) MinionStrike(i int, to UnitID) bool {
	m := &s.Minions[i]
	st := minionStats[m.BK]
	if m.AtkT > 0 || m.St.stunned() || !s.live(to) || s.teamOf(to) != enemy(m.Team) || s.distTo(to, m.Body.Pos()) > st.Reach {
		return false
	}
	m.AtkT = max(1, Ticks(st.Interval))
	m.Act, m.ActT = ActAttack, Ticks(AttackAnim)
	if p, ok := s.pointOf(to, m.Body.Pos()); ok && p != m.Body.Pos() {
		m.Facing = uint8(dirToward(m.Body.Pos(), p))
	}
	dmg := st.Dmg * m.Grow * m.St.factor(SKDmgDealt, SKDmgDealt)
	if st.ShotSpeed == 0 {
		s.queueHit(Hit{From: m.ID, Seat: -1, Team: m.Team, To: to, Dmg: dmg, Kind: HitMinion})
		return true
	}
	s.launch(Missile{From: m.ID, Seat: -1, Team: m.Team, To: to, At: m.Body.Pos(),
		Speed: st.ShotSpeed, Dmg: dmg, Kind: ShotMinion, Hit: HitMinion})
	return true
}
