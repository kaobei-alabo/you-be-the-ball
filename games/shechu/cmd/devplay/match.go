package main

import (
	"fmt"
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/screen"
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

// ghosts collects what the check found, and counts the ticks it ran.
type ghosts struct {
	mu       sync.Mutex
	on       bool
	first    error
	ticks    int
	selftest int // a made-up violation at this tick (-ghost-selftest)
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
	if !m.g.on || m.g.first != nil {
		return p, evs
	}
	if m.g.selftest > 0 && m.g.ticks == m.g.selftest {
		m.g.first = fmt.Errorf("self test: a made-up violation at tick %d", m.g.ticks)
		return p, evs
	}
	if s := rules.StateOf(m.RealtimeMatch); s != nil {
		if err := s.CheckSolid(); err != nil {
			m.g.first = err
		}
	}
	return p, evs
}

// found is the first violation and how many ticks the host has stepped.
func (g *ghosts) found() (error, int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.first, g.ticks
}

// setupFor is a match of n seats, everyone a person (the rules refuse
// computer seats); seat i's peer is "seat<i>".
func setupFor(n int, seed uint64) game.MatchSetup {
	s := game.MatchSetup{Game: rules.Info.ID, Seed: seed}
	for i := range n {
		s.Seats = append(s.Seats, game.Seat{ID: game.SeatID(i), Peer: fmt.Sprintf("seat%d", i), Name: fmt.Sprintf("座位%d", i+1)})
	}
	return s
}

// gameFor is the registered game with the ghost check, whose screens are
// recorded in views so the window can measure and shoot them.
func gameFor(o opts, g *ghosts, views *[]*screen.View) shell.Game {
	var ropts []rules.Option
	if o.start > 0 {
		ropts = append(ropts, rules.StartAt(o.start))
	}
	res := screen.NewResources()
	return shell.Realtime[rules.Picture, rules.Input, rules.Event](rules.Info, checked{Game: rules.New(ropts...), g: g},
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

// driverFor is the driver called name for a seat.
func driverFor(name string, seat game.SeatID, seed uint64) (devdrive.Driver, error) {
	s := seed*7919 + uint64(seat)
	switch name {
	case "stand":
		return devdrive.Stand(), nil
	case "lane":
		return devdrive.Lane(int(seat) % 3), nil
	case "chaos":
		return devdrive.Chaos(s), nil
	case "wallhug":
		return devdrive.WallHug(s), nil
	case "walk":
		return walkScript(), nil
	case "hq":
		return hqScript(), nil
	}
	return nil, fmt.Errorf("no driver %q (stand, lane, chaos, wallhug, walk, hq)", name)
}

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
