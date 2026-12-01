package game

import (
	"errors"
	"fmt"
	"log"
	"slices"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/control"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// remote is the controller of a LAN guest's actor: it replays the keys the
// guest last sent [spec 19.1 L1].
type remote struct{ in sim.Input }

func (r *remote) Next(sim.State) sim.Input { return r.in }

// lanHost is the room owner's side of a LAN game: it seats guests in the
// lobby, routes their keys to their actors and broadcasts every tick.
type lanHost struct {
	net    *netplay.Host
	ip     string // shown on the lobby as 房間 IP
	guests map[netplay.GuestID]lobby.PlayerNo
	seed   func() uint64
}

// openLANHost starts listening on cfg.
func openLANHost(cfg netplay.HostConfig, seed func() uint64) (*lanHost, error) {
	h, err := netplay.Listen(cfg)
	if err != nil {
		return nil, fmt.Errorf("open room: %w", err)
	}
	ip, err := netplay.LocalIPv4()
	if err != nil {
		log.Printf("game: no LAN address to show: %v", err)
	}
	return &lanHost{net: h, ip: ip, guests: map[netplay.GuestID]lobby.PlayerNo{}, seed: seed}, nil
}

// close ends the room for everyone.
func (h *lanHost) close() {
	if err := h.net.Close(); err != nil {
		log.Printf("game: close room: %v", err)
	}
}

// pump applies everything guests did since the last frame, in order, then
// gives each guest's actor its keys for this frame: the next ones the guest
// pressed, so a tap between two frames is not lost [spec D15].
// inLobby says whether the host is on the lobby screen: only then may
// guests join or send lobby commands. m is the running match (or the zero
// match); its controllers are replaced, never modified in place, when a
// guest leaves.
func (h *lanHost) pump(lb lobby.State, m match, inLobby bool) (lobby.State, match) {
	for _, msg := range h.net.Poll() {
		switch msg.Kind {
		case netplay.MsgJoin:
			lb = h.join(lb, msg.Guest, inLobby)
		case netplay.MsgLeave:
			lb, m = h.leave(lb, m, msg.Guest)
		case netplay.MsgLobby:
			if p, ok := h.guests[msg.Guest]; ok && inLobby {
				lb = applyGuestCmd(lb, p, msg.Lobby)
			}
		}
	}
	for id, in := range h.net.Inputs() {
		if p, ok := h.guests[id]; ok {
			m.setInput(p, in)
		}
	}
	return lb, m
}

func (h *lanHost) join(lb lobby.State, id netplay.GuestID, inLobby bool) lobby.State {
	if !inLobby {
		h.net.Reject(id, netplay.ReasonInMatch)
		return lb
	}
	next, p, err := lobby.Join(lb)
	if err != nil {
		h.net.Reject(id, netplay.ReasonFull)
		return lb
	}
	h.guests[id] = p
	h.net.Welcome(id, p)
	return next
}

// leave frees the guest's seat; mid-match an AI takes the actor over
// [spec 19.1 L3].
func (h *lanHost) leave(lb lobby.State, m match, id netplay.GuestID) (lobby.State, match) {
	p, ok := h.guests[id]
	if !ok {
		return lb, m // left before being welcomed
	}
	delete(h.guests, id)
	if next, err := lobby.Leave(lb, p); err == nil {
		lb = next
	} else if !errors.Is(err, lobby.ErrUnknownPlayer) {
		log.Printf("game: guest %d leaves: %v", p, err)
	}
	return lb, m.withAI(p, h.seed())
}

// applyGuestCmd runs one validated guest command; a refused one (e.g. the
// character is taken) leaves the lobby as it was.
func applyGuestCmd(lb lobby.State, p lobby.PlayerNo, c netplay.LobbyCmd) lobby.State {
	var next lobby.State
	var err error
	switch c.Op {
	case netplay.OpCycle:
		next, err = lobby.Cycle(lb, p, c.Dir)
	case netplay.OpSetReady:
		next, err = lobby.SetReady(lb, p, c.Ready)
	default:
		return lb
	}
	if err != nil {
		return lb
	}
	return next
}

// setInput hands a guest's latest keys to its actor, if it has one.
func (m match) setInput(p lobby.PlayerNo, in sim.Input) {
	if a, ok := m.cast.ActorOf(p); ok {
		if r, ok := m.ctrls[a].(*remote); ok {
			r.in = in
		}
	}
}

// withAI returns the match with player p's actor handed to the computer.
func (m match) withAI(p lobby.PlayerNo, seed uint64) match {
	a, ok := m.cast.ActorOf(p)
	if !ok || int(a) >= len(m.ctrls) {
		return m
	}
	m.ctrls = slices.Clone(m.ctrls)
	m.ctrls[a] = aiFor(a, seed)
	m.cast.Players = slices.Clone(m.cast.Players)
	m.cast.Players[a] = 0
	return m
}

// broadcast sends this tick's picture to every guest and refreshes the
// LAN listing.
func (h *lanHost) broadcast(screen netplay.Screen, lb lobby.State, m match, evs []sim.Event) {
	u := netplay.Update{Screen: screen, Lobby: lb}
	if screen != netplay.ScreenLobby {
		u.Match = &netplay.MatchView{State: m.state, Events: evs, Chars: m.cast.Chars, Seats: seatsOf(m.cast)}
	}
	h.net.Broadcast(u)
	h.net.SetAnnounce(announceOf(lb, screen == netplay.ScreenLobby))
}

// seatsOf lists the humans of a match.
func seatsOf(c lobby.Match) []netplay.Seat {
	var out []netplay.Seat
	for i, p := range c.Players {
		if p != 0 {
			out = append(out, netplay.Seat{Actor: sim.ActorID(i), Player: p})
		}
	}
	return out
}

func announceOf(lb lobby.State, inLobby bool) netplay.Announce {
	a := netplay.Announce{Seats: lb.HeadCount()}
	free := false
	for _, s := range lb.Slots {
		switch {
		case s.Player == lobby.Host:
			a.HostChar = s.Char
			a.Humans++
		case s.Human():
			a.Humans++
		default:
			free = true
		}
	}
	a.Joinable = inLobby && free
	return a
}

var _ control.Controller = (*remote)(nil)
