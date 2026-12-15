package bot

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestSurvey is a development aid for tuning the presets, skipped unless
// SHECHU_SURVEY is set (to "all" or a comma list of setups: none, stand,
// lane, caster, botlike, good): it plays whole 3v3 practice matches on
// seeds SHECHU_SEEDS (from,to; default 101,110) at both strengths and
// prints, per match and in sum, how they end and what a person would
// notice (seats stuck in their base, an empty lane, deaths, abilities).
func TestSurvey(t *testing.T) {
	v := os.Getenv("SHECHU_SURVEY")
	if v == "" {
		t.Skip("SHECHU_SURVEY not set")
	}
	kinds := []string{"none", "stand", "lane", "caster", "botlike", "good"}
	if v != "all" {
		kinds = strings.Split(v, ",")
	}
	from, to := 101, 110
	if r := strings.Split(os.Getenv("SHECHU_SEEDS"), ","); len(r) == 2 {
		from, _ = strconv.Atoi(r[0])
		to, _ = strconv.Atoi(r[1])
	}
	var mu sync.Mutex
	sums := map[string]*surveySum{}
	t.Cleanup(func() {
		for _, k := range kinds {
			for str := range 2 {
				if s := sums[fmt.Sprintf("%s/%d", k, str)]; s != nil {
					t.Logf("SUM %-8s str %d: %s", k, str, s)
				}
			}
		}
	})
	for _, k := range kinds {
		for str := range 2 {
			for seed := from; seed <= to; seed++ {
				t.Run(fmt.Sprintf("%s/%d/%d", k, str, seed), func(t *testing.T) {
					t.Parallel()
					r := surveyOne(t, k, str, uint64(seed))
					mu.Lock()
					key := fmt.Sprintf("%s/%d", k, str)
					if sums[key] == nil {
						sums[key] = &surveySum{}
					}
					sums[key].add(r)
					mu.Unlock()
				})
			}
		}
	}
}

// surveyResult is one match as the survey saw it.
type surveyResult struct {
	blueWon, lightsOut  bool
	seconds             int
	baseStuck           [sim.MaxSeats]int // longest ticks at full health near its own 總公司, nothing near, after 0:40
	emptyLane           [2]int            // ticks a team of three had an empty lane while two shared one
	deaths, towerDeaths [sim.MaxSeats]int
	casts               [sim.MaxSeats][3]int
	chars               [sim.MaxSeats]int
	computer            [sim.MaxSeats]bool
	bigWasted, bigCasts int
	personKills, kills  int
	fell                []string
}

// surveyOne plays one whole practice 3v3 and logs what it saw.
func surveyOne(t *testing.T, kind string, str int, seed uint64) surveyResult {
	sv := surveyOf(t, kind, str, seed, 0, nil)
	if !sv.ended {
		t.Fatal("the match did not end")
	}
	t.Logf("%s str %d seed %d: blue won %v (%d s) stuck %v empty %v deaths %v tower %v casts %v chars %v fell %v",
		kind, str, seed, sv.r.blueWon, sv.r.seconds, ticksToS(sv.r.baseStuck[:]), [2]int{sv.r.emptyLane[0] / sim.TPS, sv.r.emptyLane[1] / sim.TPS},
		sv.r.deaths, sv.r.towerDeaths, sv.r.casts, sv.r.chars, sv.r.fell)
	return sv.r
}

// surveyOf plays a practice 3v3 for ticks (0: to its end) with the survey
// looking at every picture; kind is what seat 0 is: none (a computer
// seat), stand, lane (walks 中路 holding Attack), caster (devdrive's),
// botlike (a computer seat of a crew of its own, at str) or good (one at
// 普通). picks, if set, skips the Pick.
func surveyOf(t *testing.T, kind string, str int, seed uint64, ticks int, picks []kit.CharID) *surveyWatch {
	m := match0{seats: 6, seed: seed, strength: str, ticks: ticks, picks: picks}
	setup := setupOf(m)
	var person devdrive.Driver
	switch kind {
	case "stand":
		person = devdrive.Stand()
	case "lane":
		person = devdrive.Lane(int(world.LaneMid))
	case "caster":
		person = devdrive.Caster(seed)
	case "botlike":
		person = standIn(setup, str)
	case "good":
		person = standIn(setup, StrengthNormal)
	}
	if person != nil {
		m.people = map[game.SeatID]devdrive.Driver{0: person}
	}
	sv := &surveyWatch{teams: rules.TeamsOf(setup)}
	for i := range sv.r.computer {
		sv.r.computer[i] = person == nil || i != 0
	}
	m.see = sv.see
	rep, _, _ := play(t, m)
	if rep.Result == nil {
		return sv
	}
	r := result(t, rep)
	sv.ended = true
	sv.r.blueWon, sv.r.lightsOut, sv.r.seconds = r.Winner == "blue", r.Reason == "lights", r.Seconds
	for _, s := range r.Seats {
		sv.r.kills += s.Kills
		if s.Seat == 0 {
			sv.r.personKills = s.Kills
		}
	}
	return sv
}

// standIn is seat 0 played by a crew of its own at strength str, as a
// stand-in person. Its crew takes the real computer seats for people, so
// it must not call them for help nor answer theirs: each would stand by
// the other.
func standIn(setup game.MatchSetup, str int) devdrive.Driver {
	c := NewCrew(setup, StrengthOf(str), 0)
	c.plan.quiet = true
	return c.Driver(0)
}

func ticksToS(v []int) []int {
	out := make([]int, len(v))
	for i, n := range v {
		out[i] = n / sim.TPS
	}
	return out
}

// surveyWatch is what the survey sees of a match, picture by picture.
type surveyWatch struct {
	ended  bool
	teams  []world.Team
	r      surveyResult
	prev   rules.Picture
	have   bool
	stuckN [sim.MaxSeats]int
}

func (sv *surveyWatch) see(p *rules.Picture) {
	if p == nil || p.Phase != rules.PhaseFight {
		return
	}
	w := world.Get()
	var lanes [2][3]int
	var alive [2]int
	for i := range p.Heroes {
		h := &p.Heroes[i]
		if h.Char < 0 {
			continue
		}
		sv.r.chars[i] = int(h.Char)
		at := pxPt(h.X, h.Y)
		in := h.Flags&(rules.HeroDead|rules.HeroAway) == 0
		if sv.have && i < len(sv.prev.Heroes) {
			ph := &sv.prev.Heroes[i]
			for k := range 3 {
				if ph.CD[k] == 0 && h.CD[k] != 0 && h.CD[k] != rules.CDLocked {
					sv.r.casts[i][k]++
					if k == 2 && sv.r.computer[i] {
						sv.r.bigCasts++
						if !sv.foeHeroWithin(p, i, at, 800) {
							sv.r.bigWasted++
						}
					}
				}
			}
			if h.Flags&rules.HeroDead != 0 && ph.Flags&rules.HeroDead == 0 {
				sv.r.deaths[i]++
				if sv.underFoe(p, i, pxPt(ph.X, ph.Y)) {
					sv.r.towerDeaths[i]++
				}
			}
		}
		t := sv.teams[i]
		hq := w.Buildings[world.HQ(t)].Box
		share := float64(h.HP) / float64(max(h.MaxHP, 1))
		if in && p.Clock >= 400 && share >= 0.97 && world.DistToBoxPx(at, hq) <= 450 && !sv.foeHeroWithin(p, i, at, sightR) && !sv.foeMinionWithin(p, i, at, 250) {
			sv.stuckN[i]++
			sv.r.baseStuck[i] = max(sv.r.baseStuck[i], sv.stuckN[i])
		} else {
			sv.stuckN[i] = 0
		}
		if in {
			alive[t]++
			if l, d := laneAt(at); l >= 0 {
				if pr := progOf(t, int(l), d); pr > gateProg+150 && pr < laneLen(int(l))-gateProg-150 {
					lanes[t][l]++
				}
			}
		}
	}
	if sv.have {
		for b := range 2 * world.NBuildings {
			if p.Building(b).Fallen && !sv.prev.Building(b).Fallen {
				sv.r.fell = append(sv.r.fell, fmt.Sprintf("%d@%d", b, p.Clock/10))
			}
		}
	}
	for t := range 2 {
		if alive[t] < 3 || p.Clock >= lateClock {
			continue
		}
		empty, shared := false, false
		for l := range 3 {
			empty = empty || lanes[t][l] == 0
			shared = shared || lanes[t][l] >= 2
		}
		if empty && shared {
			sv.r.emptyLane[t]++
		}
	}
	sv.prev, sv.have = *p, true
}

func (sv *surveyWatch) foeHeroWithin(p *rules.Picture, i int, at world.Pt, r float64) bool {
	for j := range p.Heroes {
		o := &p.Heroes[j]
		if sv.teams[j] != sv.teams[i] && o.Char >= 0 && o.Flags&(rules.HeroDead|rules.HeroAway) == 0 && world.DistPx(pxPt(o.X, o.Y), at) <= r {
			return true
		}
	}
	return false
}

func (sv *surveyWatch) foeMinionWithin(p *rules.Picture, i int, at world.Pt, r float64) bool {
	for k := range p.NMinions() {
		m := p.Minion(k)
		if m.Team != sv.teams[i] && m.Team <= world.TeamRed && world.DistPx(pxPt(m.X, m.Y), at) <= r {
			return true
		}
	}
	return false
}

// underFoe is whether at is inside a standing enemy building's range.
func (sv *surveyWatch) underFoe(p *rules.Picture, i int, at world.Pt) bool {
	w := world.Get()
	for b := range w.Buildings {
		wb := &w.Buildings[b]
		if wb.Team != sv.teams[i] && !p.Building(b).Fallen && world.DistToBoxPx(at, wb.Box) <= wb.Range+8 {
			return true
		}
	}
	return false
}

// surveySum adds the matches of one setup and strength.
type surveySum struct {
	n, blue, lights, seconds int
	stuck45, stuckMax        int
	emptyComp, emptyMax      int
	deaths, towerDeaths      int
	seats                    int
	bigCasts, bigWasted      int
	kills, personKills       int
	castsByChar              map[int]*[3]int
	charN                    map[int]int
}

func (s *surveySum) add(r surveyResult) {
	s.n++
	if r.blueWon {
		s.blue++
	}
	if r.lightsOut {
		s.lights++
	}
	s.seconds += r.seconds
	s.bigCasts, s.bigWasted, s.kills, s.personKills = s.bigCasts+r.bigCasts, s.bigWasted+r.bigWasted, s.kills+r.kills, s.personKills+r.personKills
	if s.castsByChar == nil {
		s.castsByChar, s.charN = map[int]*[3]int{}, map[int]int{}
	}
	for i := range 6 {
		if !r.computer[i] {
			continue
		}
		s.seats++
		s.deaths += r.deaths[i]
		s.towerDeaths += r.towerDeaths[i]
		if r.baseStuck[i] > 45*sim.TPS {
			s.stuck45++
		}
		s.stuckMax = max(s.stuckMax, r.baseStuck[i])
		c := r.chars[i]
		if s.castsByChar[c] == nil {
			s.castsByChar[c] = &[3]int{}
		}
		s.charN[c]++
		for k := range 3 {
			s.castsByChar[c][k] += r.casts[i][k]
		}
	}
	for t := range 2 {
		s.emptyComp += r.emptyLane[t]
		s.emptyMax = max(s.emptyMax, r.emptyLane[t])
	}
}

func (s *surveySum) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d matches: blue won %d, lights out %d, mean %d s; seats stuck >45 s %d (longest %d s); empty lane mean %d s/team (most %d s); deaths/seat %.2f (under buildings %d); big casts %d wasted %d; kills/match %.1f (person %.1f)\n",
		s.n, s.blue, s.lights, s.seconds/max(s.n, 1), s.stuck45, s.stuckMax/sim.TPS, s.emptyComp/max(2*s.n, 1)/sim.TPS, s.emptyMax/sim.TPS,
		float64(s.deaths)/float64(max(s.seats, 1)), s.towerDeaths, s.bigCasts, s.bigWasted, float64(s.kills)/float64(max(s.n, 1)), float64(s.personKills)/float64(max(s.n, 1)))
	for c := range kit.CharID(kit.NChars) {
		if n := s.charN[int(c)]; n > 0 {
			v := s.castsByChar[int(c)]
			fmt.Fprintf(&b, "   %s x%d: %.1f / %.1f / %.1f\n", kit.Get(c).Name, n, float64(v[0])/float64(n), float64(v[1])/float64(n), float64(v[2])/float64(n))
		}
	}
	return b.String()
}
