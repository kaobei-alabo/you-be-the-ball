package bot

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// sight is one Picture read once a tick for every computer seat: the
// 社畜, the minions with the lane each walks, the buildings and the
// flags. It holds fixed arrays only, so reading a picture allocates
// nothing; it is everything a guest's screen could know.
type sight struct {
	tick      uint32
	phase     rules.Phase
	phaseLeft int     // ticks
	clock     int     // 0.1 s
	waveIn    float64 // s
	heroes    [maxSeats]heroSeen
	nHeroes   int
	minions   [maxMinions]minionSeen
	nMinions  int
	bldg      [2 * world.NBuildings]rules.BldRec
	flagOn    [maxSeats]int8 // the seat each seat's 列管 flag is on, or -1
	pick      [maxSeats]rules.PickPic
	nPick     int
}

// heroSeen is one seat's 社畜 as the picture shows it.
type heroSeen struct {
	in     bool // drawn, in the fight, not away, not dead
	at     world.Pt
	team   world.Team
	char   kit.CharID
	hp     float64
	share  float64 // of its most health
	maxHP  float64
	status uint32
	flags  uint8
	cd     [3]uint8
	lvl    int
	lane   int8    // the lane it is on, or -1
	d      float64 // how far along that lane (from the blue end)
}

// minionSeen is one minion: where, whose, and its place on its lane.
type minionSeen struct {
	at   world.Pt
	team world.Team
	lane int8 // -1 off every lane
	d    float64
	out  bool // still on its way out of its 總公司: nothing can hit it yet
}

// read fills s from p; teams are the seats' teams (rules.TeamsOf). It
// returns how many records it looked at, for the work count.
func (s *sight) read(p *rules.Picture, teams []world.Team) int {
	s.tick, s.phase, s.phaseLeft = p.Tick, p.Phase, int(p.PhaseLeft)
	s.clock, s.waveIn = int(p.Clock), float64(p.WaveIn)/10
	s.nHeroes = min(len(p.Heroes), maxSeats, len(teams))
	for i := range s.nHeroes {
		s.heroes[i] = seeHero(&p.Heroes[i], teams[i], p.Phase)
		s.flagOn[i] = -1
	}
	s.nPick = min(len(p.Pick), maxSeats)
	copy(s.pick[:s.nPick], p.Pick)
	for i := range s.bldg {
		s.bldg[i] = p.Building(i)
	}
	for _, z := range p.Zones {
		if z.Kind == rules.ZoneKindFlag && int(z.Owner) < s.nHeroes {
			s.flagOn[z.Owner] = int8(int(z.HP) - heroID0)
		}
	}
	s.nMinions = 0
	n := p.NMinions()
	for i := range n {
		r := p.Minion(i)
		if s.nMinions == maxMinions {
			break
		}
		m := &s.minions[s.nMinions]
		s.nMinions++
		m.at, m.team, m.out = pxPt(r.X, r.Y), r.Team, r.Leaving()
		m.lane, m.d = laneAt(m.at)
	}
	return s.nHeroes + n + len(p.Zones)
}

// seeHero is one HeroPic as a heroSeen.
func seeHero(h *rules.HeroPic, t world.Team, ph rules.Phase) heroSeen {
	out := heroSeen{team: t, char: kit.CharID(max(h.Char, 0)), lane: -1, flags: h.Flags, status: h.Status,
		cd: h.CD, lvl: int(h.Lvl)}
	out.in = ph == rules.PhaseFight && h.Char >= 0 && h.Flags&(rules.HeroAway|rules.HeroDead) == 0
	if h.Char < 0 {
		return out
	}
	out.at, out.hp = pxPt(h.X, h.Y), float64(h.HP)
	out.maxHP = float64(max(h.MaxHP, 1))
	out.share = float64(h.HP) / out.maxHP
	out.lane, out.d = laneAt(out.at)
	return out
}

// pxPt is a pictured whole-pixel point as a world.Pt.
func pxPt(x, y int16) world.Pt { return world.Pt{X: int32(x) * world.Sub, Y: int32(y) * world.Sub} }

// front is the farthest any minion of team t has come along lane l,
// measured from t's own end (progress), and whether there is one. A wave
// still walking out of its 總公司 counts: walking with it is how a
// computer player meets its own first wave.
func (s *sight) front(t world.Team, l int) (float64, bool) {
	best, ok := 0.0, false
	for i := range s.nMinions {
		m := &s.minions[i]
		if m.team != t || int(m.lane) != l {
			continue
		}
		if p := progOf(t, l, m.d); !ok || p > best {
			best, ok = p, true
		}
	}
	return best, ok
}

// foeFront is the nearest to t's own end any enemy minion is on lane l,
// as t's progress, and whether there is one.
func (s *sight) foeFront(t world.Team, l int) (float64, bool) {
	best, ok := 0.0, false
	for i := range s.nMinions {
		m := &s.minions[i]
		if m.team == t || m.team > world.TeamRed || m.out || int(m.lane) != l {
			continue
		}
		if p := progOf(t, l, m.d); !ok || p < best {
			best, ok = p, true
		}
	}
	return best, ok
}

// minionsNear is how many minions of team t stand within r px of at and
// can be hit: a wave still walking out is no reason to cast an area.
func (s *sight) minionsNear(t world.Team, at world.Pt, r float64) int {
	n := 0
	for i := range s.nMinions {
		if m := &s.minions[i]; m.team == t && !m.out && world.DistPx(m.at, at) <= r {
			n++
		}
	}
	return n
}

// covered is how many minions of team t stand within building i's range,
// where the building shoots them before any 社畜 (one still walking out
// does not shield anyone).
func (s *sight) covered(t world.Team, i int) int {
	b := &world.Get().Buildings[i]
	n := 0
	for k := range s.nMinions {
		if m := &s.minions[k]; m.team == t && !m.out && world.DistToBoxPx(m.at, b.Box) < b.Range {
			n++
		}
	}
	return n
}

// shoots is whether building i can shoot now: standing and not blacked
// out by 全棟停電.
func (s *sight) shoots(i int) bool { return !s.bldg[i].Fallen && !s.bldg[i].Dark }
