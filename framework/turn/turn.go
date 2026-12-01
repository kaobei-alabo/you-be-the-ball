// Package turn keeps a turn-based game in step without Raft: the host decides
// every move against the game's rules, applies it and sends every guest the
// whole game (a room.State snapshot) after each step [spec Q2, D13]. So every
// player always holds the full game, which a later step uses to hand the host
// role over when the host leaves.
//
// The rules and receipts are framework/consensus/room's: a retried move ID
// gets its original step number, and a refused move gets the game's error.
// Both ends implement game.Sync, as lan.Player does, so a match screen does
// not know which way its game is kept in step.
package turn

import (
	"context"
	"errors"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/play"
)

// Version names the wire format; both ends must match.
const Version = "you-be-the-ball/turn/1"

// ErrNoHost: the move could not reach the host. It may still have been
// played; retry with the same ID to find out.
var ErrNoHost = errors.New("turn: no host reachable")

// ReasonFull refuses a guest when every seat of the roster is taken.
const ReasonFull = play.ReasonGame + 1

// Options tunes the link; zero values take framework/play's defaults.
type Options struct {
	Timeout, Heartbeat time.Duration
}

func config(o Options) play.Config[update] {
	// No Merge: every update carries the whole game and the recent refusals,
	// so the newest one says everything a skipped one did.
	return play.Config[update]{Version: Version, Timeout: o.Timeout, Heartbeat: o.Heartbeat}
}

// poll is how often both ends look for messages; turns are not frames.
const poll = 2 * time.Millisecond

type command struct {
	ID   string
	Body []byte
}

type noInput struct{} // turn-based games send no per-frame input

type update struct {
	Snapshot []byte    // room.State.Snapshot after the latest step
	Refused  []refusal // the latest refused moves, so a guest learns why
}

type refusal struct{ Peer, ID, Err string }

// maxRefused bounds the refusals sent with every update.
const maxRefused = 64

// signal wakes a reader of a one-slot channel without blocking.
func signal(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

// ---- host ----------------------------------------------------------------

// Host is the end that decides. It plays as the roster's first member and
// seats guests in roster order as they join.
type Host struct {
	p       *play.Host[command, noInput, update]
	me      string
	changes chan struct{}
	done    chan struct{}
	wg      sync.WaitGroup

	mu      sync.Mutex
	st      *room.State
	roster  []string
	seats   map[play.GuestID]string
	next    int // roster index of the next guest to seat
	refused []refusal
}

// NewHost starts the game of s on ln. ln is closed by Close.
func NewHost(ln net.Listener, s room.Setup, g game.Game, o Options) (*Host, error) {
	st, err := room.NewState(s, g)
	if err != nil {
		return nil, err
	}
	h := &Host{st: st, me: s.Roster[0].Peer, next: 1, seats: map[play.GuestID]string{},
		changes: make(chan struct{}, 1), done: make(chan struct{})}
	for _, m := range s.Roster {
		h.roster = append(h.roster, m.Peer)
	}
	h.p = play.Listen[command, noInput, update](ln, config(o))
	h.wg.Add(1)
	go h.loop()
	return h, nil
}

func (h *Host) loop() {
	defer h.wg.Done()
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		select {
		case <-h.done:
			return
		case <-t.C:
		}
		for _, m := range h.p.Poll() {
			switch m.Kind {
			case play.MsgJoin:
				h.seat(m.Guest)
			case play.MsgLeave:
				h.mu.Lock()
				delete(h.seats, m.Guest)
				h.mu.Unlock()
			case play.MsgCmd:
				h.mu.Lock()
				if peer, ok := h.seats[m.Guest]; ok {
					_, _ = h.play(peer, m.Cmd.ID, m.Cmd.Body)
				}
				h.mu.Unlock()
			}
		}
	}
}

// seat gives a joining guest the next roster seat and the game so far.
func (h *Host) seat(id play.GuestID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.next >= len(h.roster) {
		h.p.Reject(id, ReasonFull)
		return
	}
	h.seats[id] = h.roster[h.next]
	h.next++
	h.p.Welcome(id, h.next) // player numbers count from 1, the host
	h.publish()
}

// play decides and applies one move. Callers hold mu.
func (h *Host) play(peer, id string, cmd []byte) (int, error) {
	if !time.Now().Before(h.st.Info().Expires) {
		return 0, room.ErrExpired
	}
	e, repeat, err := h.st.Decide(peer, id, cmd)
	if err != nil {
		h.refuse(peer, id, err)
		return 0, err
	}
	if repeat != nil {
		return repeat.Seq, nil // its receipt is already in every guest's copy
	}
	r := h.st.Apply(e)
	if r.Err != "" {
		err := errors.New(r.Err)
		h.refuse(peer, id, err)
		return 0, err
	}
	h.publish()
	return r.Seq, nil
}

func (h *Host) refuse(peer, id string, err error) {
	h.refused = append(h.refused, refusal{peer, id, err.Error()})
	if n := len(h.refused); n > maxRefused {
		h.refused = slices.Clone(h.refused[n-maxRefused:])
	}
	h.publish()
}

// publish sends every guest the game as it is now. Callers hold mu.
func (h *Host) publish() {
	snap, err := h.st.Snapshot()
	if err != nil {
		return // a state that cannot be encoded cannot be sent either; the next step retries
	}
	h.p.Broadcast(update{Snapshot: snap, Refused: slices.Clone(h.refused)})
	signal(h.changes)
}

// Submit plays the host's own move.
func (h *Host) Submit(_ context.Context, id string, cmd []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.play(h.me, id, cmd)
}

// State is the game's current state.
func (h *Host) State() []byte {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.st.View()
}

// Changes is signalled after each step.
func (h *Host) Changes() <-chan struct{} { return h.changes }

// Close ends the room for every guest.
func (h *Host) Close() error {
	select {
	case <-h.done:
		return nil
	default:
	}
	close(h.done)
	h.wg.Wait()
	return h.p.Close()
}

// ---- guest ---------------------------------------------------------------

// Guest is a seated player: it sends its moves to the host and keeps the
// copy of the game the host sends.
type Guest struct {
	p       *play.Guest[command, noInput, update]
	g       game.Game
	me      string
	changes chan struct{}
	done    chan struct{}
	wg      sync.WaitGroup

	mu      sync.Mutex
	st      *room.State
	refused []refusal
	updated chan struct{} // closed and replaced on every new copy
}

// JoinGuest joins the host over c and waits for the game so far.
func JoinGuest(ctx context.Context, c net.Conn, g game.Game, o Options) (*Guest, error) {
	p, err := play.Join[command, noInput, update](ctx, c, config(o))
	if err != nil {
		return nil, err
	}
	gst := &Guest{p: p, g: g, changes: make(chan struct{}, 1), done: make(chan struct{}), updated: make(chan struct{})}
	for gst.st == nil {
		gst.take()
		if err := p.Err(); err != nil {
			return nil, err
		}
		select {
		case <-ctx.Done():
			_ = p.Close()
			return nil, ctx.Err()
		case <-time.After(poll):
		}
	}
	roster := gst.st.Setup().Roster
	if n := p.Player(); n < 2 || n > len(roster) {
		_ = p.Close()
		return nil, errors.New("turn: host gave an invalid seat")
	}
	gst.me = roster[p.Player()-1].Peer
	gst.wg.Add(1)
	go gst.loop()
	return gst, nil
}

func (g *Guest) loop() {
	defer g.wg.Done()
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		select {
		case <-g.done:
			return
		case <-t.C:
		}
		g.take()
	}
}

// take keeps the newest copy the host sent, if any.
func (g *Guest) take() {
	fs := g.p.Updates()
	if len(fs) == 0 {
		return
	}
	u := fs[len(fs)-1].Update
	st, err := room.Restore(u.Snapshot, g.g)
	if err != nil {
		return // an untrusted copy that does not decode is ignored
	}
	g.mu.Lock()
	g.st, g.refused = st, u.Refused
	close(g.updated)
	g.updated = make(chan struct{})
	g.mu.Unlock()
	signal(g.changes)
}

// Me is this guest's peer name in the roster.
func (g *Guest) Me() string { return g.me }

// Submit sends a move and waits until the host's copy shows it played or
// refused. It gives up with ErrNoHost when ctx ends or the room is gone.
func (g *Guest) Submit(ctx context.Context, id string, cmd []byte) (int, error) {
	sent := false
	for {
		g.mu.Lock()
		seq, played := g.st.Receipt(g.me, id)
		refused := g.refusedLocked(id)
		updated := g.updated
		g.mu.Unlock()
		switch {
		case played:
			return seq, nil
		case refused != nil && sent:
			return 0, refused
		case g.p.Err() != nil:
			return 0, ErrNoHost
		case !sent:
			g.p.Send(command{ID: id, Body: cmd})
			sent = true
		}
		select {
		case <-updated:
		case <-ctx.Done():
			return 0, ErrNoHost
		case <-time.After(50 * time.Millisecond): // to notice a lost room
		}
	}
}

func (g *Guest) refusedLocked(id string) error {
	for i := len(g.refused) - 1; i >= 0; i-- {
		if r := g.refused[i]; r.Peer == g.me && r.ID == id {
			return errors.New(r.Err)
		}
	}
	return nil
}

// State is this guest's copy of the game's state.
func (g *Guest) State() []byte {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.st.View()
}

// Changes is signalled after each new copy.
func (g *Guest) Changes() <-chan struct{} { return g.changes }

// Err is nil while the room lasts.
func (g *Guest) Err() error { return g.p.Err() }

// Close leaves the room.
func (g *Guest) Close() error {
	select {
	case <-g.done:
		return nil
	default:
	}
	close(g.done)
	g.wg.Wait()
	return g.p.Close()
}
