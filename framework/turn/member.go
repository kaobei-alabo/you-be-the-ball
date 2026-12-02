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

// Links is how the members of one game reach one another: framework/node,
// bound to the game's protocol, in the app.
type Links interface {
	// Listen serves the game; only its host listens.
	Listen() net.Listener
	// Dial reaches the member peer, if it is hosting.
	Dial(ctx context.Context, peer string) (net.Conn, error)
}

// Hand-over timing. A member that loses the host tries each member who may
// host next, in order [spec Q4]: the first of them hosts, the others join
// it. Each waits for those before it for up to grace, the time they may
// take to notice the host is gone; past that they are taken to be gone too.
const (
	grace       = 1500 * time.Millisecond
	dialTimeout = 400 * time.Millisecond
	retry       = 50 * time.Millisecond
	// handoverFor bounds a hand-over: with nobody reachable by then, the
	// game is over for this member.
	handoverFor = 10 * time.Second
	// settleEvery: a member that took over keeps checking whether someone
	// before it in order hosts too, and if so steps down and joins them.
	// Two may host when the link between them was down: a guest cut off
	// from the network cannot tell that from the host being gone.
	settleEvery = time.Second
)

// ErrKicked: the host kicked this member [spec Q13].
var ErrKicked = errors.New("turn: kicked by the host")

// ErrClosed: the member left, or the game ended with nobody left to host.
var ErrClosed = errors.New("turn: left the game")

// Member is one player's end of a turn-based game that outlives its host:
// when the host leaves, the next member in order hosts from the copy every
// member holds, and the others join them; steps go on from the same
// version [spec Q2, Q4]. It is a game.Sync, so a screen never sees the
// change, only moves that wait a moment.
type Member struct {
	l       Links
	g       game.Game
	me      string
	o       Options
	changes chan struct{}
	done    chan struct{}
	wg      sync.WaitGroup

	mu    sync.Mutex
	host  *Host    // set while this member hosts
	guest *Guest   // set while it is a guest
	at    string   // who hosts
	ahead []string // who was before this member in order when it took over
	err   error    // why this member's game ended
}

// Create starts the game of s, hosted by its roster's first member, me.
func Create(l Links, s room.Setup, g game.Game, o Options) (*Member, error) {
	h, err := NewHost(l.Listen(), s, g, o)
	if err != nil {
		return nil, err
	}
	m := newMember(l, g, s.Roster[0].Peer, o)
	m.becomeHost(h)
	return m, nil
}

// Enter joins, as me, the game hosted by host.
func Enter(ctx context.Context, l Links, host string, g game.Game, me string, o Options) (*Member, error) {
	gst, err := enter(ctx, l, host, g, me, o)
	if err != nil {
		return nil, err
	}
	m := newMember(l, g, me, o)
	m.becomeGuest(gst, host)
	return m, nil
}

func enter(ctx context.Context, l Links, host string, g game.Game, me string, o Options) (*Guest, error) {
	c, err := l.Dial(ctx, host)
	if err != nil {
		return nil, err
	}
	return JoinGuest(ctx, c, g, me, o)
}

func newMember(l Links, g game.Game, me string, o Options) *Member {
	m := &Member{l: l, g: g, me: me, o: o, changes: make(chan struct{}, 1), done: make(chan struct{})}
	m.wg.Add(1)
	go m.watch()
	return m
}

func (m *Member) becomeHost(h *Host) {
	m.mu.Lock()
	m.host, m.guest, m.at = h, nil, m.me
	m.mu.Unlock()
	signal(m.changes)
}

func (m *Member) becomeGuest(g *Guest, host string) {
	m.mu.Lock()
	m.host, m.guest, m.at = nil, g, host
	m.mu.Unlock()
	signal(m.changes)
}

// watch passes on every change, and takes over or finds the new host when
// the host leaves.
func (m *Member) watch() {
	defer m.wg.Done()
	t := time.NewTicker(retry)
	defer t.Stop()
	for {
		m.mu.Lock()
		h, g := m.host, m.guest
		m.mu.Unlock()
		var end <-chan struct{}
		switch {
		case h != nil:
			end = h.changes
		case g != nil:
			end = g.changes
		default:
			return
		}
		select {
		case <-m.done:
			return
		case <-end:
			signal(m.changes)
		case <-t.C:
		}
		if g != nil && g.Err() != nil && m.lost(g) {
			m.wg.Add(1)
			go m.settling()
		}
	}
}

// lost handles the end of g's link: reports whether this member now hosts.
func (m *Member) lost(g *Guest) bool {
	// The host's last update may have come just before the end: stop the
	// guest's own reader, then take it.
	_ = g.Close()
	g.take()
	var re play.RejectError
	errors.As(g.Err(), &re)
	if over, _ := g.Over(); over || re.Reason == ReasonKicked || re.Reason == ReasonNoSeat {
		m.end(g, re.Reason)
		return false
	}
	if m.o.Admit != nil && !m.o.Admit(m.me, g.State()) {
		// The game already shut this member out, as a kick does: the link
		// dropping is the host sending them away, not the host being gone.
		m.end(g, ReasonKicked)
		return false
	}
	m.mu.Lock()
	old := m.at
	m.mu.Unlock()
	return m.handover(old, g.Snapshot(), g)
}

func (m *Member) end(g *Guest, r play.Reason) {
	_ = g.Close()
	m.mu.Lock()
	if r == ReasonKicked {
		m.err = ErrKicked
	} else {
		m.err = ErrClosed
	}
	m.mu.Unlock()
	signal(m.changes)
}

// handover finds the next host after old, from the game in snap: this
// member, or another it joins. Reports whether this member now hosts.
func (m *Member) handover(old string, snap []byte, g *Guest) bool {
	_ = g.Close()
	st, err := room.Restore(snap, m.g)
	if err != nil {
		m.end(g, play.ReasonHostLost)
		return false
	}
	order := m.order(st)
	order = slices.DeleteFunc(order, func(p string) bool { return p == old })
	start := time.Now()
	for time.Since(start) < handoverFor {
		select {
		case <-m.done:
			return false
		default:
		}
		for i, c := range order {
			if c == m.me {
				h, err := Resume(m.l.Listen(), snap, m.g, m.me, m.o)
				if err != nil {
					m.end(g, play.ReasonHostLost)
					return false
				}
				m.becomeHost(h)
				m.mu.Lock()
				m.ahead = append([]string{old}, order[:i]...)
				m.mu.Unlock()
				return true
			}
			if gst, ok := m.tryJoin(c); ok {
				m.becomeGuest(gst, c)
				return false
			}
			// c may not have noticed the host left yet: wait for it, then
			// for those after it, but not past their grace.
			if time.Since(start) < grace*time.Duration(i+1) {
				break
			}
		}
		time.Sleep(retry)
	}
	m.end(g, play.ReasonHostLost)
	return false
}

// settling runs settle while this member hosts after taking over. It runs
// apart from watch, since reaching a member who is gone takes a while.
func (m *Member) settling() {
	defer m.wg.Done()
	t := time.NewTicker(settleEvery)
	defer t.Stop()
	for {
		select {
		case <-m.done:
			return
		case <-t.C:
		}
		h := m.Hosting()
		if h == nil || m.settle(h) {
			return
		}
	}
}

// settle steps down if a member who was before this one when it took over
// hosts too, and joins them; it reports whether it did. Those are taken
// from when it took over, not from the game now: hosting alone, this
// member may since have marked them all gone.
func (m *Member) settle(h *Host) bool {
	m.mu.Lock()
	ahead := slices.Clone(m.ahead)
	m.mu.Unlock()
	for _, c := range ahead {
		gst, ok := m.tryJoin(c)
		if !ok {
			continue
		}
		m.mu.Lock()
		still := m.host == h
		if still {
			m.host, m.guest, m.at = nil, gst, c
		}
		m.mu.Unlock()
		if !still {
			_ = gst.Close() // this member left meanwhile
			return true
		}
		_ = h.Close() // its guests find the other host as after any host leaving
		signal(m.changes)
		return true
	}
	return false
}

func (m *Member) tryJoin(peer string) (*Guest, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()
	g, err := enter(ctx, m.l, peer, m.g, m.me, m.o)
	return g, err == nil
}

// order is who may host, first first.
func (m *Member) order(st *room.State) []string {
	if m.o.Order != nil {
		return m.o.Order(st.View())
	}
	return st.Info().Roster
}

// Submit plays a move. While the host is changing it returns ErrNoHost, so
// a turn.Player sends it again to the new host, with the same ID.
func (m *Member) Submit(ctx context.Context, id string, cmd []byte) (int, error) {
	m.mu.Lock()
	h, g := m.host, m.guest
	m.mu.Unlock()
	switch {
	case h != nil:
		return h.Submit(ctx, id, cmd)
	case g != nil:
		return g.Submit(ctx, id, cmd)
	}
	return 0, ErrNoHost
}

// State is the game's current state, as this member has it.
func (m *Member) State() []byte {
	m.mu.Lock()
	h, g := m.host, m.guest
	m.mu.Unlock()
	if h != nil {
		return h.State()
	}
	return g.State()
}

// Changes is signalled after the state, the host or Err changes.
func (m *Member) Changes() <-chan struct{} { return m.changes }

// Over reports whether the game has ended, and what its record keeps.
func (m *Member) Over() (bool, []byte) {
	m.mu.Lock()
	h, g := m.host, m.guest
	m.mu.Unlock()
	if h != nil {
		return h.Over()
	}
	return g.Over()
}

// Host is who hosts now, as far as this member knows.
func (m *Member) Host() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.at
}

// Me is this member's peer.
func (m *Member) Me() string { return m.me }

// Hosting is this member's Host while it hosts, else nil; framework/session
// uses it for what only the host does, such as kicking.
func (m *Member) Hosting() *Host {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.host
}

// Err is nil while this member is in the game: ErrKicked, or ErrClosed.
func (m *Member) Err() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.err
}

// Close leaves the game. A host leaving hands it over to the next member.
func (m *Member) Close() error {
	select {
	case <-m.done:
		return nil
	default:
	}
	close(m.done)
	m.wg.Wait()
	m.mu.Lock()
	h, g := m.host, m.guest
	m.host, m.guest = nil, nil
	if m.err == nil {
		m.err = ErrClosed
	}
	m.mu.Unlock()
	if h != nil {
		return h.Close()
	}
	if g != nil {
		return g.Close()
	}
	return nil
}

var _ game.Sync = (*Member)(nil)
