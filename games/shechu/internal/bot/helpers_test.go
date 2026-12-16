package bot

import (
	"fmt"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/proof"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The tests play whole matches through the proof harness (proof.Run), so
// its check of the hard rule (sim's CheckSolid on the host state, and
// every picture as a guest draws it) runs on every step. proof.Run builds
// the rules itself, with every seat a person's; the computer seats are
// then the crew's drivers, which see exactly the picture the wrapper would
// hand them (the one the step before made).

// game is one test match: its size, seed, strength, and the seats that
// are not computer players with their drivers.
type match0 struct {
	seats    int
	seed     uint64
	strength int
	people   map[game.SeatID]devdrive.Driver
	ticks    int
	start    time.Duration
	options  game.Options
	// redStrength, if set, is the red team's strength (StrengthOf(i-1)),
	// so the two presets can play each other.
	redStrength int
	// see, if set, is shown every picture seat 0's driver is given.
	see func(*rules.Picture)
	// picks, if set, is every seat's 社畜 (the Pick phase is skipped).
	picks []kit.CharID
}

// setupOf is the setup proof.Run makes for m (gametest.Setup with p0, p1 …).
func setupOf(m match0) game.MatchSetup {
	names := make([]string, m.seats)
	for i := range names {
		names[i] = fmt.Sprintf("p%d", i)
	}
	s := gametest.Setup(rules.Info.ID, names, 0)
	s.Seed, s.Options = m.seed, m.options
	return s
}

// play runs m and returns proof's report, the crew and what the watcher saw.
func play(t testing.TB, m match0) (proof.Report, *Crew, *watch) {
	t.Helper()
	setup := setupOf(m)
	var only []game.SeatID
	for i := range m.seats {
		if _, ok := m.people[game.SeatID(i)]; !ok {
			only = append(only, game.SeatID(i))
		}
	}
	c := NewCrew(setup, StrengthOf(m.strength), only...)
	for _, b := range c.seats {
		if m.redStrength > 0 && b.team == world.TeamRed {
			b.str = StrengthOf(m.redStrength - 1)
		}
	}
	w := newWatch(rules.TeamsOf(setup), c)
	ticks := m.ticks
	if ticks == 0 {
		ticks = 21*60*sim.TPS + 60*sim.TPS
	}
	rep := proof.Run(t, proof.RunConfig{Seats: m.seats, Seed: m.seed, Ticks: ticks, Start: m.start, Options: m.options, Picks: m.picks,
		Drivers: func(id game.SeatID) devdrive.Driver {
			var d devdrive.Driver = c.Driver(id)
			if p, ok := m.people[id]; ok {
				d = p
			}
			if id == 0 {
				return watched{d: d, w: w, see: m.see}
			}
			return d
		}})
	return rep, c, w
}

// watched is seat 0's driver with the watcher looking at every picture.
type watched struct {
	d   devdrive.Driver
	w   *watch
	see func(*rules.Picture)
}

func (d watched) Next(p *rules.Picture, me game.SeatID) rules.Input {
	d.w.see(p)
	if d.see != nil {
		d.see(p)
	}
	return d.d.Next(p, me)
}

// watch measures a match from its pictures: levels, the abilities cast
// (a cooldown that was 0 and is not), buildings that fell, and each
// computer seat's longest stretch standing still outside a fight or a heal.
type watch struct {
	teams    []world.Team
	crew     *Crew
	prev     rules.Picture
	have     bool
	topLvl   [sim.MaxSeats]int
	casts    map[[2]int]int // (社畜, slot) cast, times
	uses     [nUses]int     // casts by use
	fallen   [2]int         // buildings each team lost
	still    [sim.MaxSeats]stillness
	longest  [sim.MaxSeats]int // ticks
	pickedAt [sim.MaxSeats]uint32
	picks    []rules.PickPic
	deaths   [sim.MaxSeats]int
	teamCast [2]int // abilities cast by each team
	minHP    [2 * world.NBuildings]uint16
	fellAt   [2 * world.NBuildings]int // seconds
}

type stillness struct {
	at world.Pt
	n  int
}

func newWatch(teams []world.Team, c *Crew) *watch {
	w := &watch{teams: teams, crew: c, casts: map[[2]int]int{}}
	for i := range w.minHP {
		w.minHP[i] = 1<<16 - 1
	}
	return w
}

func (w *watch) see(p *rules.Picture) {
	if p == nil {
		return
	}
	if p.Phase == rules.PhasePick || p.Phase == rules.PhaseLineup {
		w.picks = append(w.picks[:0], p.Pick...)
	}
	for i := range p.Heroes {
		h := &p.Heroes[i]
		w.topLvl[i] = max(w.topLvl[i], int(h.Lvl))
		if w.have && i < len(w.prev.Heroes) && h.Char >= 0 {
			for k := range 3 {
				if w.prev.Heroes[i].CD[k] == 0 && h.CD[k] != 0 && h.CD[k] != rules.CDLocked {
					w.casts[[2]int{int(h.Char), k}]++
					w.uses[traitsOf(kit.CharID(h.Char))[k].use]++
					w.teamCast[w.teams[i]]++
				}
			}
		}
		w.idle(p, i)
		if w.have && i < len(w.prev.Heroes) && h.Flags&rules.HeroDead != 0 && w.prev.Heroes[i].Flags&rules.HeroDead == 0 {
			w.deaths[i]++
		}
	}
	if w.have {
		for i := range 2 * world.NBuildings {
			w.minHP[i] = min(w.minHP[i], p.Building(i).HP)
			if p.Building(i).Fallen && !w.prev.Building(i).Fallen {
				w.fellAt[i] = int(p.Clock) / 10
				w.fallen[world.Get().Buildings[i].Team]++
			}
		}
	}
	w.prev, w.have = *p, true
}

// idle counts seat i's stretch standing still (within 8 px) in the
// fight, alive, with no enemy 社畜 within sightR, no enemy minion within
// 250 px, and not in its 總公司's heal ring.
func (w *watch) idle(p *rules.Picture, i int) {
	h := &p.Heroes[i]
	st := &w.still[i]
	at := pxPt(h.X, h.Y)
	busy := p.Phase != rules.PhaseFight || h.Char < 0 || h.Flags&(rules.HeroDead|rules.HeroAway) != 0 ||
		world.DistToBoxPx(at, world.Get().Buildings[world.HQ(w.teams[i])].Box) <= sim.HQHealR ||
		w.foeNear(p, i, at)
	if busy || world.DistPx(at, st.at) > 8 {
		st.at, st.n = at, 0
		return
	}
	st.n++
	w.longest[i] = max(w.longest[i], st.n)
}

func (w *watch) foeNear(p *rules.Picture, i int, at world.Pt) bool {
	for j := range p.Heroes {
		o := &p.Heroes[j]
		if w.teams[j] != w.teams[i] && o.Char >= 0 && o.Flags&(rules.HeroDead|rules.HeroAway) == 0 &&
			world.DistPx(pxPt(o.X, o.Y), at) <= sightR {
			return true
		}
	}
	for k := range p.NMinions() {
		r := p.Minion(k)
		if r.Team != w.teams[i] && world.DistPx(pxPt(r.X, r.Y), at) <= 250 {
			return true
		}
	}
	return false
}

// result is the decoded result of a report, failing t without one.
func result(t testing.TB, rep proof.Report) rules.Result {
	t.Helper()
	if rep.Result == nil {
		t.Fatal("the match did not end")
	}
	r, err := rules.DecodeResult(rep.Result)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
