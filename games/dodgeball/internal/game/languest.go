package game

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/view"
)

// guestView is what a LAN guest shows: the latest picture the host sent,
// paced by paceCount [spec 19.1 L1, L6]. It is a value; tick returns a new
// one.
type guestView struct {
	screen netplay.Screen
	lobby  lobby.State
	state  sim.State
	fx     view.Fx
	chars  []string       // character id per ActorID of the current match
	seats  []netplay.Seat // humans of the current match
	queue  []netplay.Update
	seen   bool // at least one update has been shown
}

// tick queues the newly received updates and shows the paced one. It
// returns the events to play as sounds this frame.
func (v guestView) tick(received []netplay.Update) (guestView, []sim.Event) {
	v.queue = append(append([]netplay.Update(nil), v.queue...), received...)
	n := paceCount(len(v.queue))
	if !v.seen && len(v.queue) > 0 {
		n = len(v.queue) // first picture: show it at once, never a blank lobby
	}
	u, evs, rest, ok := consume(v.queue, n)
	v.queue = rest
	if !ok {
		v.fx = v.fx.Tick()
		return v, nil
	}
	v.seen = true
	v.screen, v.lobby = u.Screen, u.Lobby
	if u.Match == nil {
		return v, nil
	}
	v.fx = v.fx.Observe(v.state, evs).Tick()
	v.state, v.chars, v.seats = u.Match.State, u.Match.Chars, u.Match.Seats
	return v, evs
}

// me is the guest's own actor in the current match.
func (v guestView) me(p lobby.PlayerNo) (sim.ActorID, bool) {
	for _, s := range v.seats {
		if s.Player == p {
			return s.Actor, true
		}
	}
	return -1, false
}
