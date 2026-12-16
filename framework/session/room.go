// Package session is a party room [spec P5]: people join, pick their
// characters, and the host chooses a game, who plays and computer seats,
// and starts matches. When the host leaves, the member who joined first
// and is still here takes over [spec Q4]; a member whose link drops keeps
// their place for Hold, then leaves [spec D14].
//
// The room is itself a turn-based game kept in step by framework/turn, so
// handing it to the next host works as it does for a match. Its rules are
// in rules.go; this file runs them on the network.
package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
	"github.com/kaobei-alabo/you-be-the-ball/framework/play"
	"github.com/kaobei-alabo/you-be-the-ball/framework/turn"
)

// Wire names the room protocol; rooms of other framework versions never
// connect.
const Wire = "you-be-the-ball/session/1"

// Hold is how long a member whose link dropped keeps their place, their
// character and their seat in a match [spec D14].
const Hold = 10 * time.Second

// Link timing: a host silent this long is taken to be gone and the next
// member takes over [spec P5: within 3 s].
const (
	Timeout   = 2 * time.Second
	Heartbeat = 250 * time.Millisecond
)

// ErrVersion: the room runs another version of the app.
var ErrVersion = errors.New("session: the room runs another version")

// Config is what a room needs from the app.
type Config struct {
	Node *node.Node
	// App is the app's version: only the same one may join [spec P5].
	App string
	// Cast is the characters, in the order a free one is given; the room
	// holds at most this many [spec Q15].
	Cast []string
	// Games finds a registered game by ID.
	Games func(id string) (game.Info, bool)
	// Name and Char are this player's nickname and preferred character.
	Name, Char string
	// Timeout and Hold override the defaults (tests).
	Timeout, Hold time.Duration
}

func (c Config) options(r *rules) turn.Options {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = Timeout
	}
	return turn.Options{
		Version:   Wire + "/" + c.App,
		Timeout:   timeout,
		Heartbeat: timeout / 8,
		Admit: func(peer string, state []byte) bool {
			s, err := decode(state)
			return err == nil && !slices.Contains(s.Banned, peer)
		},
		Order: order,
	}
}

func (c Config) hold() time.Duration {
	if c.Hold > 0 {
		return c.Hold
	}
	return Hold
}

// order is who takes over the room: the members in the order they joined,
// leaving out those away [spec Q4].
func order(state []byte) []string {
	s, err := decode(state)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range s.Members {
		if !m.Away {
			out = append(out, m.Peer)
		}
	}
	return out
}

func proto(roomID string) string { return "/ybtb/room/" + roomID }

// Room is this player's place in a room.
type Room struct {
	cfg     Config
	id      string
	m       *turn.Member
	player  *turn.Player // the player's own commands, whose outcomes Results reports
	ops     *turn.Player // the room's own: away, back, release, host
	changes chan struct{}
	done    chan struct{}
	wg      sync.WaitGroup

	mu      sync.Mutex
	away    map[string]time.Time // host only: when each away member's link dropped
	kicked  map[string]time.Time // host only: when each kicked player's link was cut
	blocked map[string]bool
	leaving bool
}

// Create opens a new room hosted by this player.
func Create(cfg Config) (*Room, error) {
	r := &rules{me: cfg.Node.ID(), cast: cfg.Cast, games: cfg.Games}
	now := time.Now()
	id := room.Token()
	setup := room.Setup{ID: id, Players: len(cfg.Cast), Created: now, Expires: now.Add(room.MaxTTL), Open: true,
		Roster: []room.Member{{Peer: cfg.Node.ID()}}}
	m, err := turn.Create(cfg.Node.Protocol(proto(id)), setup, r, cfg.options(r))
	if err != nil {
		return nil, err
	}
	rm := start(cfg, id, m)
	if err := rm.join(context.Background()); err != nil {
		rm.Close()
		return nil, err
	}
	return rm, nil
}

// Join enters the room an invite or a Listing points to.
func Join(ctx context.Context, cfg Config, inv node.Invite) (*Room, error) {
	cfg.Node.Learn(inv.Host)
	r := &rules{me: cfg.Node.ID(), cast: cfg.Cast, games: cfg.Games}
	m, err := turn.Enter(ctx, cfg.Node.Protocol(proto(inv.Room)), inv.Host.ID.String(), r, cfg.Node.ID(), cfg.options(r))
	var re play.RejectError
	switch {
	case errors.As(err, &re) && re.Reason == play.ReasonVersion:
		return nil, ErrVersion
	case errors.As(err, &re) && re.Reason == turn.ReasonNoSeat:
		return nil, ErrBanned // the host does not admit this player
	case err != nil:
		return nil, fmt.Errorf("session: join: %w", err)
	}
	rm := start(cfg, inv.Room, m)
	if err := rm.join(ctx); err != nil {
		rm.Close()
		return nil, err
	}
	return rm, nil
}

func start(cfg Config, id string, m *turn.Member) *Room {
	r := &Room{cfg: cfg, id: id, m: m, player: turn.NewPlayer(m), ops: turn.NewPlayer(m), changes: make(chan struct{}, 1), done: make(chan struct{}),
		away: map[string]time.Time{}, kicked: map[string]time.Time{}, blocked: map[string]bool{}}
	r.serveListing()
	r.wg.Add(1)
	go r.run()
	return r
}

// join puts this player in the room, with their name, character and
// addresses, and waits for the host's answer.
func (r *Room) join(ctx context.Context) error {
	c, err := r.joinCommand()
	if err != nil {
		return err
	}
	_, err = r.submit(ctx, c)
	return known(err)
}

func (r *Room) joinCommand() (Command, error) {
	info, err := r.cfg.Node.AddrInfo()
	if err != nil {
		return Command{}, err
	}
	var addrs []string
	for _, a := range info.Addrs {
		addrs = append(addrs, a.String())
	}
	return Command{Op: OpJoin, Name: r.cfg.Name, Char: r.cfg.Char, Addrs: addrs}, nil
}

// known turns a refusal, which comes back from the host as text, into the
// error it was, so callers can use errors.Is.
func known(err error) error {
	if err == nil {
		return nil
	}
	for _, k := range []error{ErrFull, ErrBanned, ErrNotHost, ErrNotMember, ErrInMatch, ErrNoGame, ErrPlayers, ErrPlayerStep, ErrHostPlays, ErrNoMatch} {
		if err.Error() == k.Error() {
			return k
		}
	}
	return err
}

// submit sends cmd and waits for the host's answer, through host changes.
func (r *Room) submit(ctx context.Context, cmd Command) (int, error) {
	b, err := json.Marshal(cmd)
	if err != nil {
		return 0, err
	}
	id := room.Token()
	for {
		seq, err := r.m.Submit(ctx, id, b)
		if !errors.Is(err, turn.ErrNoHost) {
			return seq, err
		}
		select {
		case <-ctx.Done():
			return 0, err
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// run keeps up with the room: it learns where members are, blocks those
// kicked, and on the host keeps track of who is here.
func (r *Room) run() {
	defer r.wg.Done()
	tick := time.NewTicker(Heartbeat)
	defer tick.Stop()
	hosting := false
	for {
		select {
		case <-r.done:
			return
		case <-r.m.Changes():
			signal(r.changes)
		case <-tick.C:
		}
		s := r.State()
		h := r.m.Hosting()
		r.learn(s, h)
		r.stay(s)
		if h == nil {
			hosting = false
			continue
		}
		if !hosting {
			hosting = true
			r.mu.Lock()
			r.away = map[string]time.Time{}
			r.mu.Unlock()
			if s.Host != r.cfg.Node.ID() {
				r.do(Command{Op: OpHost}) // it took over
			}
		}
		r.tend(h, s)
	}
}

// kickGrace is how long a host waits, after sending a kicked player away,
// before blocking them, so that being told comes before the cut.
const kickGrace = 2 * time.Second

// learn remembers where every member is, for when the host changes, and
// blocks every kicked player. A host blocks them only a while after tend
// has sent them away, or they could take the cut link for the host being
// gone.
func (r *Room) learn(s State, h *turn.Host) {
	for _, m := range s.Members {
		if m.Peer == r.cfg.Node.ID() {
			continue
		}
		if info, err := addrInfo(m); err == nil {
			r.cfg.Node.Learn(info)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var online []string
	if h != nil {
		online = h.Online()
	}
	now := time.Now()
	for _, p := range s.Banned {
		if r.blocked[p] {
			continue
		}
		if h != nil {
			if slices.Contains(online, p) {
				continue // tend sends them away first
			}
			if since, ok := r.kicked[p]; !ok {
				r.kicked[p] = now
				continue
			} else if now.Sub(since) < kickGrace {
				continue
			}
		}
		r.blocked[p] = true
		r.cfg.Node.Block(p, true)
	}
}

// stay joins again when this player is no longer in the room though
// nobody kicked them: they were away past Hold, cut off from the others,
// and are back. They take the first free character if theirs went.
func (r *Room) stay(s State) {
	r.mu.Lock()
	leaving := r.leaving
	r.mu.Unlock()
	if _, ok := s.Member(r.Me()); ok || leaving || r.Err() != nil || slices.Contains(s.Banned, r.Me()) {
		return
	}
	if c, err := r.joinCommand(); err == nil {
		r.do(c)
	}
}

// tend is the host's watch over the members: kicked links are cut, a
// member whose link dropped is away, then released after Hold; one who
// comes back is back [spec D14].
func (r *Room) tend(h *turn.Host, s State) {
	online := h.Online()
	for _, p := range s.Banned {
		if slices.Contains(online, p) {
			h.Kick(p)
		}
	}
	if m := s.Match; m != nil && !slices.Contains(online, m.Host) {
		// A real-time match ends with its host [spec D3]; a turn-based one
		// is handed to the next player and goes on [spec Q4].
		if info, ok := r.cfg.Games(m.Setup.Game); ok && info.Mode == game.Realtime {
			r.do(Command{Op: OpEnd})
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	for _, m := range s.Members {
		here := slices.Contains(online, m.Peer)
		switch {
		case here && m.Away:
			delete(r.away, m.Peer)
			r.do(Command{Op: OpBack, Peer: m.Peer})
		case !here && !m.Away:
			r.away[m.Peer] = now
			r.do(Command{Op: OpAway, Peer: m.Peer})
		case !here && m.Away:
			since, ok := r.away[m.Peer]
			if !ok {
				r.away[m.Peer] = now // away before this host took over: the hold starts now
			} else if now.Sub(since) >= r.cfg.hold() {
				delete(r.away, m.Peer)
				r.do(Command{Op: OpRelease, Peer: m.Peer})
			}
		}
	}
}

// do plays one of the room's own commands without waiting for it. Its
// outcome is not needed: one refused is tried again on a later tick if
// it still applies.
func (r *Room) do(c Command) {
	b, err := json.Marshal(c)
	if err != nil {
		return // a Command always encodes
	}
	r.ops.Play(b)
	r.ops.Results()
}

// Send asks the room to do c and returns at once, with no outcome
// reported: for what the app keeps saying until the room shows it (see
// shell/party), where a refusal only means it already has.
func (r *Room) Send(c Command) { r.do(c) }

// Do asks the room to do c and returns at once; the outcome comes from
// Results.
func (r *Room) Do(c Command) turn.PlayID {
	b, err := json.Marshal(c)
	if err != nil {
		return 0 // a Command always encodes
	}
	return r.player.Play(b)
}

// Results are the outcomes of Do since the last call. A refusal is one of
// this package's errors where it is one (errors.Is).
func (r *Room) Results() []turn.PlayResult {
	out := r.player.Results()
	for i := range out {
		out[i].Err = known(out[i].Err)
	}
	return out
}

// State is the room as this member has it.
func (r *Room) State() State {
	s, err := decode(r.m.State())
	if err != nil {
		return State{}
	}
	return s
}

// Changes is signalled after the room changes.
func (r *Room) Changes() <-chan struct{} { return r.changes }

// ID is the room's.
func (r *Room) ID() string { return r.id }

// Me is this player's peer.
func (r *Room) Me() string { return r.cfg.Node.ID() }

// Host is who hosts now.
func (r *Room) Host() string { return r.m.Host() }

// Err is nil while this player is in the room: turn.ErrKicked once kicked,
// turn.ErrClosed once it ended for them.
func (r *Room) Err() error { return r.m.Err() }

// Invite is the invite to this room, pointing to its host.
func (r *Room) Invite() (node.Invite, error) {
	host := r.Host()
	if host == r.Me() {
		info, err := r.cfg.Node.AddrInfo()
		return node.Invite{Room: r.id, Host: info}, err
	}
	m, ok := r.State().Member(host)
	if !ok {
		return node.Invite{}, errors.New("session: the host is not known yet")
	}
	info, err := addrInfo(m)
	return node.Invite{Room: r.id, Host: info}, err
}

// Close leaves the room. A host leaving hands it to the next member.
func (r *Room) Close() error {
	select {
	case <-r.done:
		return nil
	default:
	}
	r.mu.Lock()
	r.leaving = true
	r.mu.Unlock()
	if r.Err() == nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_, _ = r.submit(ctx, Command{Op: OpLeave}) // so the others need not wait out Hold
		cancel()
	}
	close(r.done)
	r.wg.Wait()
	r.stopListing()
	r.player.Close()
	r.ops.Close()
	return r.m.Close()
}

func signal(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}
