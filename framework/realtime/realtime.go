// Package realtime runs a game.RealtimeGame between a host and its guests:
// the host steps the match a frame at a time with every player's input and
// sends everyone what to show; a guest sends its input each frame and gets
// the picture back, paced so Wi-Fi bursts do not make it stutter or lag.
// The game only writes its rules and its screen [spec P4].
//
// The link is framework/play. Each player claims their seat by peer name
// when they join. Over libp2p (framework/node) the link authenticates the
// peer, so nobody can take another player's seat; over plain TCP (a match
// played alone, tests) the claim is trusted.
package realtime

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/play"
)

// Options tunes the link. Version must match on both ends; Wire names it
// from the game so different games and versions never connect.
type Options struct {
	Version            string
	Timeout, Heartbeat time.Duration
}

// Wire is the link version for a game: the framework's wire, the game's ID
// and the game's own version.
func Wire(info game.Info) string { return "realtime/1/" + info.ID + "/" + info.Version }

// ReasonUnknownSeat turns away a guest whose claimed peer has no seat.
const ReasonUnknownSeat = play.ReasonGame + 1

// ErrHostLeft: the host left, so the match is over without a result [spec D3].
var ErrHostLeft = errors.New("realtime: the host left")

// claim is the only command: a guest names the peer whose seat it takes.
type claim struct{ Peer string }

// frame is what the host sends each frame.
type frame[S, E any] struct {
	State  S
	Events []E // every event since the guest's previous frame
	Over   bool
	Result []byte
	Hold   Hold
}

// ResumeSeconds is how long everyone counts down together before a paused
// match goes on, so nobody is caught off guard.
const ResumeSeconds = 3

// Hold is a match its host has stopped: paused, or counting down to go on.
// The game is not stepped meanwhile, and keys pressed are dropped.
type Hold struct {
	Paused    bool
	Countdown int // frames left before play goes on; 0: not counting down
}

// Held reports whether the match is stopped.
func (h Hold) Held() bool { return h.Paused || h.Countdown > 0 }

func config[S, E any](o Options) play.Config[frame[S, E]] {
	return play.Config[frame[S, E]]{
		Version:   o.Version,
		Timeout:   o.Timeout,
		Heartbeat: o.Heartbeat,
		// A guest that skips a frame still gets its events: a sound is not lost.
		Merge: func(older, newer frame[S, E]) frame[S, E] {
			newer.Events = slices.Concat(older.Events, newer.Events)
			return newer
		},
	}
}

// ---- host ----------------------------------------------------------------

// Host runs a match. Call Frame once per frame, TPS times a second.
type Host[S any, I comparable, E any] struct {
	p     *play.Host[claim, I, frame[S, E]]
	match game.RealtimeMatch[S, I, E]
	setup game.MatchSetup
	seats map[play.GuestID]game.SeatID
	auth  map[play.GuestID]string // who each link is, as its link authenticated them; "" if it cannot tell
	away  map[game.SeatID]bool
	tps   int
	hold  Hold
	over  bool
	last  S      // the latest picture
	res   []byte // the final result, once over
}

// NewHost starts a match of g for setup and serves it on ln. Seat 0 is the
// host's own. ln is closed by Close.
func NewHost[S any, I comparable, E any](ln net.Listener, g game.RealtimeGame[S, I, E], setup game.MatchSetup, o Options) (*Host[S, I, E], error) {
	if err := setup.Validate(); err != nil {
		_ = ln.Close()
		return nil, err
	}
	m, err := g.NewMatch(setup)
	if err != nil {
		_ = ln.Close()
		return nil, fmt.Errorf("realtime: start the match: %w", err)
	}
	h := &Host[S, I, E]{match: m, setup: setup, seats: map[play.GuestID]game.SeatID{}, auth: map[play.GuestID]string{}, away: map[game.SeatID]bool{}, tps: g.TPS()}
	// Players who have not joined yet are away until they do.
	for _, s := range setup.Humans()[1:] {
		h.away[s.ID] = true
		m.Away(s.ID)
	}
	h.p = play.Listen[claim, I, frame[S, E]](ln, config[S, E](o))
	return h, nil
}

// Addr is where guests connect.
func (h *Host[S, I, E]) Addr() net.Addr { return h.p.Addr() }

// Frame advances the match one frame with the host's own input and sends
// the result to every guest. It returns what to show; once over is true the
// match has ended, and Frame only keeps sending the end.
func (h *Host[S, I, E]) Frame(mine I) (state S, events []E, over bool, result []byte) {
	if h.over {
		// Keep sending the end, so a guest that joins or comes back late
		// still learns the match is over and how it ended.
		h.seatGuests()
		h.p.Broadcast(frame[S, E]{State: h.last, Over: true, Result: h.res})
		return h.last, nil, true, h.res
	}
	h.seatGuests()
	if h.hold.Held() {
		h.p.DropInputs()
		if h.hold.Countdown > 0 {
			h.hold.Countdown--
		}
		h.p.Broadcast(frame[S, E]{State: h.last, Hold: h.hold})
		return h.last, nil, false, nil
	}
	inputs := map[game.SeatID]I{0: mine}
	for id, in := range h.p.Inputs() {
		if seat, ok := h.seats[id]; ok {
			inputs[seat] = in
		}
	}
	state, events = h.match.Step(inputs)
	over, result = h.match.Over()
	h.over, h.last, h.res = over, state, result
	h.p.Broadcast(frame[S, E]{State: state, Events: events, Over: over, Result: result})
	return state, events, over, result
}

// Pause stops the match for everyone until Resume.
func (h *Host[S, I, E]) Pause() {
	if !h.over {
		h.hold = Hold{Paused: true}
	}
}

// Resume counts everyone down, ResumeSeconds, then the match goes on.
func (h *Host[S, I, E]) Resume() {
	if h.hold.Paused {
		h.hold = Hold{Countdown: ResumeSeconds * h.tps}
	}
}

// Hold is whether the match is stopped, as guests are told.
func (h *Host[S, I, E]) Hold() Hold { return h.hold }

// seatGuests welcomes joining guests, seats them by their claim and tells
// the game who left or came back.
func (h *Host[S, I, E]) seatGuests() {
	for _, m := range h.p.Poll() {
		switch m.Kind {
		case play.MsgJoin:
			h.auth[m.Guest] = m.Peer
			h.p.Welcome(m.Guest, 0) // seated by its claim, which comes next
		case play.MsgCmd:
			h.claim(m.Guest, m.Cmd.Peer)
		case play.MsgLeave:
			delete(h.auth, m.Guest)
			if seat, ok := h.seats[m.Guest]; ok {
				delete(h.seats, m.Guest)
				h.away[seat] = true
				h.match.Away(seat)
			}
		}
	}
}

// claim seats guest id in peer's seat. A link that authenticates its peer
// may only claim that peer's seat, and takes it over from an older link of
// the same peer that has not timed out yet: the player came back on a new
// link before the host noticed the old one drop [spec D14]. A claim the
// link cannot vouch for only gets a seat nobody holds.
func (h *Host[S, I, E]) claim(id play.GuestID, peer string) {
	auth := h.auth[id]
	seat, ok := h.setup.SeatOf(peer)
	if !ok || seat == 0 || auth != "" && auth != peer {
		h.turnAway(id) // no such seat, the host's own, or someone else's
		return
	}
	if !h.away[seat] {
		old, held := h.holder(seat)
		if auth == "" || !held || h.auth[old] != peer {
			h.turnAway(id) // taken
			return
		}
		delete(h.seats, old) // the same player's older link: no Away, they are back already
		delete(h.auth, old)
		h.p.Kick(old)
		h.seats[id] = seat
		return
	}
	h.seats[id], h.away[seat] = seat, false
	h.match.Back(seat)
}

// turnAway drops a link that has no seat; a kicked link reports no leave.
func (h *Host[S, I, E]) turnAway(id play.GuestID) {
	delete(h.auth, id)
	h.p.Kick(id)
}

// holder is the link sitting in seat.
func (h *Host[S, I, E]) holder(seat game.SeatID) (play.GuestID, bool) {
	for id, s := range h.seats {
		if s == seat {
			return id, true
		}
	}
	return 0, false
}

// Close ends the match for every guest.
func (h *Host[S, I, E]) Close() error { return h.p.Close() }

// ---- guest ---------------------------------------------------------------

// Guest plays a seat of a match the host runs. Call Frame once per frame.
type Guest[S any, I comparable, E any] struct {
	p     *play.Guest[claim, I, frame[S, E]]
	seat  game.SeatID
	queue []frame[S, E]
	shown frame[S, E]
	seen  bool
}

// Join takes peer's seat of the match served over c.
func Join[S any, I comparable, E any](ctx context.Context, c net.Conn, setup game.MatchSetup, peer string, o Options) (*Guest[S, I, E], error) {
	seat, ok := setup.SeatOf(peer)
	if !ok {
		_ = c.Close()
		return nil, fmt.Errorf("realtime: %q has no seat", peer)
	}
	p, err := play.Join[claim, I, frame[S, E]](ctx, c, config[S, E](o))
	if err != nil {
		return nil, err
	}
	p.Send(claim{Peer: peer})
	return &Guest[S, I, E]{p: p, seat: seat}, nil
}

// Seat is this guest's seat.
func (g *Guest[S, I, E]) Seat() game.SeatID { return g.seat }

// Frame sends this frame's input and returns the picture to show now, with
// every event since the last call. ok is false until the first picture
// arrives. err is ErrHostLeft once the host is gone before the match ended.
func (g *Guest[S, I, E]) Frame(mine I) (state S, events []E, ok bool, over bool, result []byte, err error) {
	g.p.Input(mine)
	for _, f := range g.p.Updates() {
		g.queue = append(g.queue, f.Update)
	}
	if !g.seen && len(g.queue) > 0 { // the first picture is shown at once
		g.shown, g.queue, g.seen = g.queue[0], g.queue[1:], true
		events = g.shown.Events
	} else if n := pace(len(g.queue)); n > 0 {
		for _, f := range g.queue[:n] {
			events = append(events, f.Events...)
		}
		g.shown, g.queue = g.queue[n-1], slices.Clone(g.queue[n:])
	}
	if g.seen && g.shown.Over {
		return g.shown.State, events, true, true, g.shown.Result, nil
	}
	if g.p.Err() != nil {
		err = ErrHostLeft
	}
	return g.shown.State, events, g.seen, false, nil, err
}

// Hold is whether the host has stopped the match, as of the picture shown.
func (g *Guest[S, I, E]) Hold() Hold { return g.shown.Hold }

// Close leaves the match.
func (g *Guest[S, I, E]) Close() error { return g.p.Close() }

// Pacing: the host sends a frame each tick, but Wi-Fi delivers them in
// bursts. A guest keeps paceBuffer frames in hand to hide the gaps (each
// adds a frame of delay), takes one extra per frame while a little behind so
// a burst does not leave it behind for good [spec D16], and jumps to the
// newest once more than paceCatchUp wait.
const (
	paceBuffer  = 1
	paceCatchUp = 4
)

// pace returns how many queued frames to take this frame.
func pace(queued int) int {
	switch {
	case queued > paceCatchUp:
		return queued - paceBuffer
	case queued > paceBuffer+1:
		return 2
	case queued > paceBuffer:
		return 1
	}
	return 0
}
