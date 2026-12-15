package main

import (
	"fmt"
	"slices"
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/screen"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
)

// checked is the rules with the ghost check: after every Step the host's
// state goes through CheckSolid, the hard rule over every live body
// (architecture 3.7, layer 3). The first violation is kept for the window
// to report; the match itself runs on unchanged.
type checked struct {
	rules.Game
	g *ghosts
}

// ghosts collects what the check found, and counts the ticks it ran. It
// also notes when each phase began and when the match ended, for the
// screenshots and the run's report, and holds the bench scene's filler.
type ghosts struct {
	mu       sync.Mutex
	on       bool
	first    error
	ticks    int
	selftest int // a made-up violation at this tick (-ghost-selftest)
	pics     *picGuard
	phaseAt  map[rules.Phase]int // host tick each phase was first pictured
	overAt   int                 // host tick the match ended, 0 before
	result   []byte
	clock    uint16                                                                                // the match clock (0.1 s) of the last picture
	fill     func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) // the bench scene, or nil
}

func (c checked) NewMatch(s game.MatchSetup) (game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], error) {
	m, err := c.Game.NewMatch(s)
	if err != nil {
		return nil, err
	}
	return &checkedMatch{RealtimeMatch: m, g: c.g}, nil
}

type checkedMatch struct {
	game.RealtimeMatch[rules.Picture, rules.Input, rules.Event]
	g *ghosts
}

func (m *checkedMatch) Step(in map[game.SeatID]rules.Input) (rules.Picture, []rules.Event) {
	p, evs := m.RealtimeMatch.Step(in)
	m.g.mu.Lock()
	defer m.g.mu.Unlock()
	m.g.ticks++
	if _, ok := m.g.phaseAt[p.Phase]; !ok {
		m.g.phaseAt[p.Phase] = m.g.ticks
	}
	m.g.clock = p.Clock
	if m.g.fill != nil {
		m.g.fill(m.RealtimeMatch, &p)
	}
	if !m.g.on || m.g.first != nil {
		return p, evs
	}
	if m.g.selftest > 0 && m.g.ticks == m.g.selftest {
		m.g.first = fmt.Errorf("self test: a made-up violation at tick %d", m.g.ticks)
		return p, evs
	}
	if s := rules.StateOf(m.RealtimeMatch); s != nil {
		if err := s.CheckSolid(); err != nil {
			m.g.first = fmt.Errorf("host tick %d: %w", m.g.ticks, err)
			return p, evs
		}
	}
	if err := m.g.pics.check(&p); err != nil {
		m.g.first = err
	}
	m.g.pics.casts(evs)
	if m.g.ticks%60 == 0 {
		m.g.pics.forget(p.Tick)
	}
	return p, evs
}

// Over notes when the match ended.
func (m *checkedMatch) Over() (bool, []byte) {
	over, res := m.RealtimeMatch.Over()
	if over {
		m.g.mu.Lock()
		if m.g.overAt == 0 {
			m.g.overAt, m.g.result = m.g.ticks, res
		}
		m.g.mu.Unlock()
	}
	return over, res
}

// phase is the host tick phase ph was first pictured, if it has been.
func (g *ghosts) phase(ph rules.Phase) (int, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	t, ok := g.phaseAt[ph]
	return t, ok
}

// ended is the host tick the match ended, the match clock then, and the
// result; 0 before.
func (g *ghosts) ended() (int, uint16, []byte) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.overAt, g.clock, g.result
}

// found is the first violation and how many ticks the host has stepped.
func (g *ghosts) found() (error, int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.first, g.ticks
}

// setupFor is a match of n seats whose last bots are computer seats (no
// peer, Bot set, as the room makes them); person i's peer is "seat<i>".
func setupFor(n, bots int, seed uint64) game.MatchSetup {
	s := game.MatchSetup{Game: rules.Info.ID, Seed: seed}
	for i := range n {
		seat := game.Seat{ID: game.SeatID(i), Peer: fmt.Sprintf("seat%d", i), Name: fmt.Sprintf("座位%d", i+1)}
		if i >= n-bots {
			seat.Peer, seat.Name, seat.Bot = "", "", true
		}
		s.Seats = append(s.Seats, seat)
	}
	return s
}

// withStrength is s with the room option 電腦強度 set to -strength, as
// the lobby would set it, so the screens say the strength the computer
// players play at (they get it from bot.WithStrength in hostRules too).
func withStrength(s game.MatchSetup, name string) game.MatchSetup {
	s.Options = game.Options{bot.OptStrength: max(0, strengthOf(name))}
	return s
}

// strengthOf is -strength as bot's strength index, or -1.
func strengthOf(name string) int {
	return slices.Index(bot.StrengthChoices, name)
}

// hostRules are the rules the host runs: the ghost check right round the
// rules' own match (so it sees the host state), and the computer players
// outside it, as the app's screen wraps them.
func hostRules(o opts, g *ghosts) bot.Rules {
	return bot.Wrap(checked{Game: rules.New(rulesOpts(o)...), g: g}, bot.WithStrength(max(0, strengthOf(o.strength))))
}

// gameFor is the registered game with the ghost check, whose screens are
// recorded in views so the window can measure and shoot them.
func gameFor(o opts, g *ghosts, views *[]*screen.View) shell.Game {
	res := screen.NewResources()
	return shell.Realtime[rules.Picture, rules.Input, rules.Event](rules.Info, hostRules(o, g),
		func(m shell.Match) (shell.RealtimeView[rules.Picture, rules.Input, rules.Event], error) {
			v, err := screen.New(m, res)
			if err != nil {
				return nil, err
			}
			if o.detail > 0 {
				v.SetDetail(o.detail)
			}
			*views = append(*views, v)
			return v, nil
		})
}

// rulesOpts are the rules' dev options devplay's flags ask for: the fight
// clock at the start, and with -skip-pick the cast given at once.
func rulesOpts(o opts) []rules.Option {
	var ropts []rules.Option
	if o.start > 0 {
		ropts = append(ropts, rules.StartAt(o.start))
	}
	if o.skipPick {
		ropts = append(ropts, rules.Picks(o.cast...))
	}
	return ropts
}

// driverFor is the driver called name for a seat.
func driverFor(name string, seat game.SeatID, seed uint64) (devdrive.Driver, error) {
	s := seed*7919 + uint64(seat)
	switch name {
	case "stand":
		return devdrive.Stand(), nil
	case "lane":
		return devdrive.Lane(int(seat) % 3), nil
	case "duel":
		return devdrive.Duel(duelLane(seat), seat^1), nil // teams alternate by seat: seat^1 is across the lane
	case "mid":
		return devdrive.Duel(1, seat^1), nil
	case "wave":
		return Wave(duelLane(seat), world.Team(seat%2)), nil // the default 分隊 (輪流) puts even seats in blue
	case "centre":
		return Centre(seat), nil
	case "push":
		if seat%2 == 1 {
			return devdrive.Stand(), nil // red stands at home …
		}
		return Wave(int(world.LaneMid), world.TeamBlue), nil // … while all of blue pushes 中路 with its waves
	case "caster":
		return devdrive.Caster(s), nil
	case "bully":
		return devdrive.Bully(s), nil
	case "centre-caster":
		return CentreCaster(seat), nil
	case "fighter":
		return Fighter(seat), nil
	case "jungler":
		return devdrive.Jungler(s), nil
	case "kiter":
		return devdrive.Kiter(s), nil
	case "camp-caster":
		return CampCaster(seat), nil
	case "campshow":
		return campShow(), nil
	case "showcase":
		return showcase(), nil
	case "chaos":
		return devdrive.Chaos(s), nil
	case "wallhug":
		return devdrive.WallHug(s), nil
	case "walk":
		return walkScript(), nil
	case "hq":
		return hqScript(), nil
	}
	return nil, fmt.Errorf("no driver %q (stand, lane, duel, mid, wave, push, centre, caster, bully, centre-caster, fighter, jungler, kiter, camp-caster, showcase, campshow, chaos, wallhug, walk, hq)", name)
}

// duelLane is the lane a duelling pair takes: seats 0 and 1 中路, 2 and 3
// 上路, 4 and 5 下路.
func duelLane(seat game.SeatID) int { return [3]int{1, 0, 2}[int(seat)/2%3] }

// walkScript is a fixed walk out of the base: after the 3-2-1, east along
// the plaza, north, north-east into the street, west, and round again, so
// a scripted run sees walls, kerbs and turns.
func walkScript() devdrive.Driver {
	const s = 60                             // ticks a second
	steps := []devdrive.Step{{Ticks: 4 * s}} // Gather and the 3-2-1
	for range 8 {
		steps = append(steps,
			devdrive.Step{Ticks: 2 * s, In: devdrive.Dir(0)},
			devdrive.Step{Ticks: 3 * s, In: devdrive.Dir(2)},
			devdrive.Step{Ticks: 2 * s, In: devdrive.Dir(1)},
			devdrive.Step{Ticks: 2 * s, In: devdrive.Dir(4)},
			devdrive.Step{Ticks: 2 * s, In: devdrive.Dir(6)},
		)
	}
	return devdrive.Script(steps...)
}

// hqScript walks a blue 社畜 from its respawn west along the plaza, then
// south into the blue 總公司's north wall and keeps pushing: a look at a
// body pressed against a building from the game camera.
func hqScript() devdrive.Driver {
	const s = 60 // ticks a second
	return devdrive.Script(
		devdrive.Step{Ticks: 4 * s},                          // Gather and the 3-2-1
		devdrive.Step{Ticks: 3 * s / 2, In: devdrive.Dir(4)}, // west
		devdrive.Step{Ticks: 60 * s, In: devdrive.Dir(6)},    // south, into the wall
	)
}
