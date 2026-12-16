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
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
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
	// alone: no other player is in the match, so the menu pauses it.
	alone bool
	// muted: the menu used this frame's keys, so the game sees none until
	// every key is let go; else the Enter that picks 繼續 would also play.
	muted bool

	over   bool
	result []byte
	done   bool
	out    Outcome
	closed bool // the view's Close was called
	// overlay holds the menu and the hold screen while a Detailed view has
	// the screen larger than the app's.
	overlay Overlay
}

// MaxDetail is the most a Detailed view may ask for; more is taken as this.
const MaxDetail = 2

// Detail is how many times ui.ScreenW x ui.ScreenH the match wants its
// screen this frame: its view's Detail, held to 1..MaxDetail, or 1 for a
// view that is not Detailed. The app sizes its screen by it.
func (s *Scene) Detail() int {
	d, ok := s.run.view().(Detailed)
	if !ok {
		return 1
	}
	return min(max(d.Detail(), 1), MaxDetail)
}

// matchRun is one running match of one game, hiding the game's types.
type matchRun interface {
	// step runs one frame; read says whether the view takes in (the menu
	// is closed).
	step(in ui.Input, read bool) (over bool, result []byte, err error)
	draw(dst *ebiten.Image)
	view() any
	close() error
}

// holder is a run whose host can stop the match (a real-time one).
type holder interface {
	hold() realtime.Hold
}

// stopper is the host's side of a holder.
type stopper interface {
	holder
	pause()
	resume()
}

// Links is how the players of a match reach one another: in the app, the
// room's node, on a protocol of the match's own (framework/node); in tests
// and a match played alone, Loopback.
type Links = turn.Links

// Loopback is Links over plain TCP on this machine: ln is where the host
// serves, and every guest dials it.
func Loopback(ln net.Listener) Links { return loopback{ln} }

type loopback struct{ ln net.Listener }

func (l loopback) Listen() net.Listener { return l.ln }
func (l loopback) Dial(ctx context.Context, _ string) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, l.ln.Addr().Network(), l.ln.Addr().String())
}

type hostConn struct {
	links Links
	setup game.MatchSetup
}

type guestConn struct {
	ctx   context.Context
	links Links
	host  string
	setup game.MatchSetup
	peer  string
}

// HostMatch starts a match of g for setup and serves it on l; this player
// sits in seat 0.
func HostMatch(g Game, l Links, setup game.MatchSetup) (*Scene, error) {
	if err := setup.Validate(); err != nil {
		return nil, err
	}
	m := Match{Setup: setup, Me: 0, Host: true}
	run, err := g.run.host(hostConn{l, setup}, m)
	if err != nil {
		return nil, err
	}
	warn := WarnHostEndsMatch
	switch {
	case len(setup.Humans()) == 1:
		warn = "" // nobody else is affected
	case g.Info.Mode == game.Turn:
		warn = WarnHostHandsOver
	}
	return &Scene{game: g, m: m, run: run, warn: warn, alone: len(setup.Humans()) == 1}, nil
}

// JoinMatch takes peer's seat in the match of g that host serves over l.
func JoinMatch(ctx context.Context, g Game, l Links, host string, setup game.MatchSetup, peer string) (*Scene, error) {
	me, ok := setup.SeatOf(peer)
	if !ok {
		return nil, fmt.Errorf("shell: %q has no seat in this match", peer)
	}
	m := Match{Setup: setup, Me: me}
	run, err := g.run.guest(guestConn{ctx, l, host, setup, peer}, m)
	if err != nil {
		return nil, err
	}
	return &Scene{game: g, m: m, run: run}, nil
}

// Match is the match this scene shows.
func (s *Scene) Match() Match { return s.m }

// Update runs one frame with its keys, read once by the app (ui.Read).
func (s *Scene) Update(in ui.Input) error {
	if s.done {
		return nil
	}
	k := keysOf(in)
	if s.over { // the end is shown until the player moves on
		if k.Confirm || k.Esc {
			s.finish(Outcome{Over: true, Result: s.result})
		}
		// The screen keeps running while the end shows, so it can finish
		// the last move (its result may come a frame after the end); moves
		// made now are refused, as the game is over.
		_, _, _ = s.run.step(ui.Input{}, true)
		return nil
	}
	p, canPause := s.run.(stopper)
	if canPause && !s.alone {
		s.menu.extra = s.pauseItem(p)
	}
	wasOpen := s.menu.open
	if wasOpen || k.Esc {
		s.muted = true // the menu has these keys
	}
	if s.menu.update(in, s.m.Host, s.run.view(), s.warn) {
		s.finish(Outcome{Left: true})
		return nil
	}
	if canPause && s.alone && s.menu.open != wasOpen {
		// With nobody else playing, the menu stops the match.
		if s.menu.open {
			p.pause()
		} else {
			p.resume()
		}
	}
	game := in
	game.Esc, game.Tab, game.F11 = false, false, false // the app's keys [spec Q19]
	if s.muted {
		if !in.Any() {
			s.muted = false // every key let go: the game may have the next
		}
		game = ui.Input{}
	}
	over, result, err := s.run.step(game, !s.menu.open)
	switch {
	case err != nil:
		s.finish(Outcome{Err: err})
	case over:
		s.over, s.result = true, result
		s.menu.open = false
	}
	return nil
}

// pauseItem is the host's 暫停全場 or 取消暫停 [spec Q14].
func (s *Scene) pauseItem(p stopper) []menuEntry {
	if p.hold().Paused {
		return []menuEntry{{label: LabelResumeAll, do: p.resume}}
	}
	return []menuEntry{{label: LabelPauseAll, do: p.pause}}
}

// Draw draws the match, its end, and the menu when open. The game draws on
// dst at whatever size it is; the menu and the hold screen are the app's,
// drawn at 1x over it (see Overlay).
func (s *Scene) Draw(dst *ebiten.Image) {
	s.run.draw(dst)
	if h, ok := s.run.(holder); ok && !s.over && !(s.alone && s.menu.open) {
		if hold := h.hold(); hold.Held() {
			tps := max(1, s.game.TPS())
			st := HoldState{Paused: hold.Paused, Countdown: (hold.Countdown + tps - 1) / tps, Mine: s.m.Host}
			s.onTop(dst, func(o *ebiten.Image) { DrawHold(o, st) })
		}
	}
	if s.over {
		if rv, ok := s.run.view().(ResultView); ok {
			rv.DrawResult(dst, s.result)
		}
		return
	}
	if s.menu.open {
		st := s.menu.state(s.warn)
		s.onTop(dst, func(o *ebiten.Image) { DrawMenu(o, st) })
	}
}

// onTop runs draw on the overlay over dst: on dst itself at 1x.
func (s *Scene) onTop(dst *ebiten.Image, draw func(*ebiten.Image)) {
	draw(s.overlay.Begin(dst))
	s.overlay.End(dst)
}

// MenuOpen reports whether the match menu is open.
func (s *Scene) MenuOpen() bool { return s.menu.open }

// Done reports how the match ended for this player, once it has.
func (s *Scene) Done() (Outcome, bool) { return s.out, s.done }

func (s *Scene) finish(o Outcome) {
	s.done, s.out = true, o
	s.closeView()
	_ = s.run.close()
}

// Close ends the scene's link (Done does it already).
func (s *Scene) Close() error {
	if s.done {
		return nil
	}
	s.done = true
	s.closeView()
	return s.run.close()
}

// closeView tells a view that is a Closer that its match is over, once.
func (s *Scene) closeView() {
	if s.closed {
		return
	}
	s.closed = true
	if c, ok := s.run.view().(Closer); ok {
		c.Close()
	}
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
		return nil, err
	}
	h, err := realtime.NewHost(c.links.Listen(), r.rules, c.setup, r.opts())
	if err != nil {
		return nil, err
	}
	return &realtimeHost[S, I, E]{h: h, v: v}, nil
}

func (r realtimeRunner[S, I, E]) guest(c guestConn, m Match) (matchRun, error) {
	v, err := r.screen(m)
	if err != nil {
		return nil, err
	}
	conn, err := c.links.Dial(c.ctx, c.host)
	if err != nil {
		return nil, fmt.Errorf("shell: reach the host: %w", err)
	}
	g, err := realtime.Join[S, I, E](c.ctx, conn, c.setup, c.peer, r.opts())
	if err != nil {
		return nil, err
	}
	return &realtimeGuest[S, I, E]{g: g, v: v}, nil
}

type realtimeHost[S any, I comparable, E any] struct {
	h *realtime.Host[S, I, E]
	v RealtimeView[S, I, E]
}

func (r *realtimeHost[S, I, E]) step(keys ui.Input, read bool) (bool, []byte, error) {
	var in I
	if read {
		in = r.v.Input(keys)
	}
	s, evs, over, result := r.h.Frame(in)
	r.v.Update(s, evs)
	return over, result, nil
}

func (r *realtimeHost[S, I, E]) draw(dst *ebiten.Image) { r.v.Draw(dst) }
func (r *realtimeHost[S, I, E]) view() any              { return r.v }
func (r *realtimeHost[S, I, E]) close() error           { return r.h.Close() }
func (r *realtimeHost[S, I, E]) hold() realtime.Hold    { return r.h.Hold() }
func (r *realtimeHost[S, I, E]) pause()                 { r.h.Pause() }
func (r *realtimeHost[S, I, E]) resume()                { r.h.Resume() }

type realtimeGuest[S any, I comparable, E any] struct {
	g *realtime.Guest[S, I, E]
	v RealtimeView[S, I, E]
}

func (r *realtimeGuest[S, I, E]) step(keys ui.Input, read bool) (bool, []byte, error) {
	var in I
	if read {
		in = r.v.Input(keys)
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
func (r *realtimeGuest[S, I, E]) hold() realtime.Hold    { return r.g.Hold() }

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
	mem, err := turn.Create(c.links, roomSetup(c.setup), r.rules, r.opts())
	if err != nil {
		return nil, err
	}
	return r.start(mem, m)
}

func (r turnRunner) guest(c guestConn, m Match) (matchRun, error) {
	mem, err := turn.Enter(c.ctx, c.links, c.host, r.rules, c.peer, r.opts())
	if err != nil {
		return nil, err
	}
	return r.start(mem, m)
}

// start shows a turn match on one member's end. The member outlives the
// host: when the host leaves, the next player hosts and the match goes on
// [spec Q4].
func (r turnRunner) start(mem *turn.Member, m Match) (matchRun, error) {
	p := turn.NewPlayer(mem)
	v, err := r.screen(m, turnPlay{mem, p})
	if err != nil {
		p.Close()
		_ = mem.Close()
		return nil, err
	}
	return &turnRun{m: mem, p: p, v: v}, nil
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

type turnRun struct {
	m *turn.Member
	p *turn.Player
	v TurnView
}

func (t *turnRun) step(keys ui.Input, read bool) (bool, []byte, error) {
	if read {
		if err := t.v.Update(keys); err != nil {
			return false, nil, err
		}
	}
	if over, result := t.m.Over(); over {
		return true, result, nil
	}
	if t.m.Err() != nil {
		return false, nil, ErrHostLeft // nobody was left to host
	}
	return false, nil, nil
}

func (t *turnRun) draw(dst *ebiten.Image) { t.v.Draw(dst) }
func (t *turnRun) view() any              { return t.v }
func (t *turnRun) close() error {
	t.p.Close()
	return t.m.Close()
}
