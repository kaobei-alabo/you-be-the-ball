package shell

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/realtime"
	"github.com/kaobei-alabo/you-be-the-ball/framework/turn"
)

// Link tunes every match's connection; zero values take the defaults.
// Tests shorten them.
var Link struct{ Timeout, Heartbeat time.Duration }

// ErrHostLeft ends a match whose host left before it was over [spec D3].
var ErrHostLeft = errors.New("shell: the host left the match")

// Outcome is how a match ended for this player.
type Outcome struct {
	Over   bool   // the match ended; Result is the game's
	Result []byte //
	Left   bool   // this player chose to leave
	Err    error  // the match ended early, e.g. ErrHostLeft
}

// Scene shows one match: it runs the rules, feeds the game's screen and owns
// the match menu. Call Update and Draw from the app's game loop, at the
// game's TPS.
type Scene struct {
	game Game
	m    Match
	run  matchRun
	menu menu
	warn string // asked before the host leaves

	over   bool
	result []byte
	done   bool
	out    Outcome
}

// matchRun is one running match of one game, hiding the game's types.
type matchRun interface {
	// step runs one frame; input says whether the view may read input (the
	// menu is closed).
	step(input bool) (over bool, result []byte, err error)
	draw(dst *ebiten.Image)
	view() any
	close() error
}

type hostConn struct {
	ln    net.Listener
	setup game.MatchSetup
}

type guestConn struct {
	ctx   context.Context
	conn  net.Conn
	setup game.MatchSetup
	peer  string
}

// HostMatch starts a match of g for setup and serves it on ln; this player
// sits in seat 0.
func HostMatch(g Game, ln net.Listener, setup game.MatchSetup) (*Scene, error) {
	if err := setup.Validate(); err != nil {
		_ = ln.Close()
		return nil, err
	}
	m := Match{Setup: setup, Me: 0, Host: true}
	run, err := g.run.host(hostConn{ln, setup}, m)
	if err != nil {
		return nil, err
	}
	warn := WarnHostEndsMatch
	if g.Info.Mode == game.Turn {
		warn = WarnHostHandsOver
	}
	return &Scene{game: g, m: m, run: run, warn: warn}, nil
}

// JoinMatch takes peer's seat in the match of g served over c.
func JoinMatch(ctx context.Context, g Game, c net.Conn, setup game.MatchSetup, peer string) (*Scene, error) {
	me, ok := setup.SeatOf(peer)
	if !ok {
		_ = c.Close()
		return nil, fmt.Errorf("shell: %q has no seat in this match", peer)
	}
	m := Match{Setup: setup, Me: me}
	run, err := g.run.guest(guestConn{ctx, c, setup, peer}, m)
	if err != nil {
		return nil, err
	}
	return &Scene{game: g, m: m, run: run}, nil
}

// Match is the match this scene shows.
func (s *Scene) Match() Match { return s.m }

// Update runs one frame. keys are this frame's presses (see Keys).
func (s *Scene) Update(k Keys) error {
	if s.done {
		return nil
	}
	if s.over { // the end is shown until the player moves on
		if k.Confirm || k.Esc {
			s.finish(Outcome{Over: true, Result: s.result})
		}
		// The screen keeps running while the end shows, so it can finish
		// the last move (its result may come a frame after the end); moves
		// made now are refused, as the game is over.
		_, _, _ = s.run.step(true)
		return nil
	}
	if s.menu.update(k, s.m.Host, s.run.view(), s.warn) {
		s.finish(Outcome{Left: true})
		return nil
	}
	over, result, err := s.run.step(!s.menu.open)
	switch {
	case err != nil:
		s.finish(Outcome{Err: err})
	case over:
		s.over, s.result = true, result
		s.menu.open = false
	}
	return nil
}

// Draw draws the match, its end, and the menu when open.
func (s *Scene) Draw(dst *ebiten.Image) {
	s.run.draw(dst)
	if s.over {
		if rv, ok := s.run.view().(ResultView); ok {
			rv.DrawResult(dst, s.result)
		}
		return
	}
	if s.menu.open {
		DrawMenu(dst, s.menu.state(s.warn))
	}
}

// MenuOpen reports whether the match menu is open.
func (s *Scene) MenuOpen() bool { return s.menu.open }

// Done reports how the match ended for this player, once it has.
func (s *Scene) Done() (Outcome, bool) { return s.out, s.done }

func (s *Scene) finish(o Outcome) {
	s.done, s.out = true, o
	_ = s.run.close()
}

// Close ends the scene's link (Done does it already).
func (s *Scene) Close() error {
	if s.done {
		return nil
	}
	s.done = true
	return s.run.close()
}

// ---- real-time -------------------------------------------------------------

type realtimeRunner[S any, I comparable, E any] struct {
	info   game.Info
	rules  game.RealtimeGame[S, I, E]
	screen func(Match) (RealtimeView[S, I, E], error)
}

func (r realtimeRunner[S, I, E]) tps() int { return r.rules.TPS() }

func (r realtimeRunner[S, I, E]) opts() realtime.Options {
	return realtime.Options{Version: realtime.Wire(r.info), Timeout: Link.Timeout, Heartbeat: Link.Heartbeat}
}

func (r realtimeRunner[S, I, E]) host(c hostConn, m Match) (matchRun, error) {
	v, err := r.screen(m)
	if err != nil {
		_ = c.ln.Close()
		return nil, err
	}
	h, err := realtime.NewHost(c.ln, r.rules, c.setup, r.opts())
	if err != nil {
		return nil, err
	}
	return &realtimeHost[S, I, E]{h: h, v: v}, nil
}

func (r realtimeRunner[S, I, E]) guest(c guestConn, m Match) (matchRun, error) {
	v, err := r.screen(m)
	if err != nil {
		_ = c.conn.Close()
		return nil, err
	}
	g, err := realtime.Join[S, I, E](c.ctx, c.conn, c.setup, c.peer, r.opts())
	if err != nil {
		return nil, err
	}
	return &realtimeGuest[S, I, E]{g: g, v: v}, nil
}

type realtimeHost[S any, I comparable, E any] struct {
	h *realtime.Host[S, I, E]
	v RealtimeView[S, I, E]
}

func (r *realtimeHost[S, I, E]) step(input bool) (bool, []byte, error) {
	var in I
	if input {
		in = r.v.Input()
	}
	s, evs, over, result := r.h.Frame(in)
	r.v.Update(s, evs)
	return over, result, nil
}

func (r *realtimeHost[S, I, E]) draw(dst *ebiten.Image) { r.v.Draw(dst) }
func (r *realtimeHost[S, I, E]) view() any              { return r.v }
func (r *realtimeHost[S, I, E]) close() error           { return r.h.Close() }

type realtimeGuest[S any, I comparable, E any] struct {
	g *realtime.Guest[S, I, E]
	v RealtimeView[S, I, E]
}

func (r *realtimeGuest[S, I, E]) step(input bool) (bool, []byte, error) {
	var in I
	if input {
		in = r.v.Input()
	}
	s, evs, ok, over, result, err := r.g.Frame(in)
	if ok {
		r.v.Update(s, evs)
	}
	if errors.Is(err, realtime.ErrHostLeft) {
		return false, nil, ErrHostLeft
	}
	return over, result, err
}

func (r *realtimeGuest[S, I, E]) draw(dst *ebiten.Image) { r.v.Draw(dst) }
func (r *realtimeGuest[S, I, E]) view() any              { return r.v }
func (r *realtimeGuest[S, I, E]) close() error           { return r.g.Close() }

// ---- turn-based ------------------------------------------------------------

type turnRunner struct {
	info   game.Info
	rules  game.TurnGame
	screen func(Match, TurnPlay) (TurnView, error)
}

func (turnRunner) tps() int { return 60 }

func (r turnRunner) opts() turn.Options {
	return turn.Options{Version: turn.Wire(r.info), Timeout: Link.Timeout, Heartbeat: Link.Heartbeat}
}

// roomSetup is the turn room for a match: its players are the roster.
func roomSetup(m game.MatchSetup) room.Setup {
	now := time.Now()
	s := room.Setup{ID: room.Token(), Created: now, Expires: now.Add(room.MaxTTL), Match: &m}
	for _, h := range m.Humans() {
		s.Roster = append(s.Roster, room.Member{Peer: h.Peer})
	}
	s.Players = len(s.Roster)
	return s
}

func (r turnRunner) host(c hostConn, m Match) (matchRun, error) {
	h, err := turn.NewHost(c.ln, roomSetup(c.setup), r.rules, r.opts())
	if err != nil {
		_ = c.ln.Close()
		return nil, err
	}
	p := turn.NewPlayer(h)
	v, err := r.screen(m, turnPlay{h, p})
	if err != nil {
		p.Close()
		_ = h.Close()
		return nil, err
	}
	return &turnHost{h: h, p: p, v: v}, nil
}

func (r turnRunner) guest(c guestConn, m Match) (matchRun, error) {
	g, err := turn.JoinGuest(c.ctx, c.conn, r.rules, c.peer, r.opts())
	if err != nil {
		return nil, err
	}
	p := turn.NewPlayer(g)
	v, err := r.screen(m, turnPlay{g, p})
	if err != nil {
		p.Close()
		_ = g.Close()
		return nil, err
	}
	return &turnGuest{g: g, p: p, v: v}, nil
}

// turnPlay is a TurnPlay over a Sync and its Player.
type turnPlay struct {
	sync game.Sync
	p    *turn.Player
}

func (t turnPlay) State() []byte               { return t.sync.State() }
func (t turnPlay) Changes() <-chan struct{}    { return t.sync.Changes() }
func (t turnPlay) Play(cmd []byte) turn.PlayID { return t.p.Play(cmd) }
func (t turnPlay) Results() []turn.PlayResult  { return t.p.Results() }

type turnHost struct {
	h *turn.Host
	p *turn.Player
	v TurnView
}

func (t *turnHost) step(input bool) (bool, []byte, error) {
	if input {
		if err := t.v.Update(); err != nil {
			return false, nil, err
		}
	}
	over, result := t.h.Over()
	return over, result, nil
}

func (t *turnHost) draw(dst *ebiten.Image) { t.v.Draw(dst) }
func (t *turnHost) view() any              { return t.v }
func (t *turnHost) close() error {
	t.p.Close()
	return t.h.Close()
}

type turnGuest struct {
	g *turn.Guest
	p *turn.Player
	v TurnView
}

func (t *turnGuest) step(input bool) (bool, []byte, error) {
	if input {
		if err := t.v.Update(); err != nil {
			return false, nil, err
		}
	}
	if over, result := t.g.Over(); over {
		return true, result, nil
	}
	if t.g.Err() != nil {
		// Until the room layer hands a turn match over [spec P5], a lost
		// host ends it.
		return false, nil, ErrHostLeft
	}
	return false, nil, nil
}

func (t *turnGuest) draw(dst *ebiten.Image) { t.v.Draw(dst) }
func (t *turnGuest) view() any              { return t.v }
func (t *turnGuest) close() error {
	t.p.Close()
	return t.g.Close()
}
