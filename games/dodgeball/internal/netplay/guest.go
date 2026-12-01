package netplay

import (
	"context"
	"encoding/gob"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// maxOutbox caps queued guest → host messages (inputs coalesce, so only a
// flood of lobby commands could reach it).
const maxOutbox = 256

// guest is a joined connection. The reader goroutine owns dec, the writer
// owns enc; everything below mu is guarded by it.
type guest struct {
	conn net.Conn
	enc  *gob.Encoder
	dec  *gob.Decoder
	tune tuning
	p    lobby.PlayerNo
	wake chan struct{}
	wg   sync.WaitGroup
	once sync.Once

	mu      sync.Mutex
	q       []Update
	out     []toHost
	in      sim.Input // current keys, resent as heartbeat
	queued  sim.Input // last input put in out
	errv    error
	leaving bool
}

// dialAddr adds the default Port when addr has none.
func dialAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	}
	return net.JoinHostPort(strings.Trim(addr, "[]"), strconv.Itoa(Port))
}

func dial(ctx context.Context, addr string) (*Guest, error) {
	ctx, cancel := context.WithTimeout(ctx, tune.timeout)
	defer cancel()
	target := dialAddr(addr)
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", target)
	if err != nil {
		return nil, fmt.Errorf("netplay: dial %s: %w", target, err)
	}
	return joinConn(ctx, c)
}

func joinConn(ctx context.Context, c net.Conn) (*Guest, error) {
	ctx, cancel := context.WithTimeout(ctx, tune.timeout)
	defer cancel()
	g := &guest{conn: c, enc: gob.NewEncoder(c), dec: gob.NewDecoder(c), tune: tune, wake: make(chan struct{}, 1)}
	if err := g.handshake(ctx); err != nil {
		_ = c.Close()
		return nil, err
	}
	g.wg.Add(2)
	go g.readLoop()
	go g.writeLoop()
	return &Guest{impl: g}, nil
}

// handshake exchanges hello and waits for Welcome or Reject, bounded by ctx.
func (g *guest) handshake(ctx context.Context) error {
	if dl, ok := ctx.Deadline(); ok {
		_ = g.conn.SetDeadline(dl)
	}
	stop := context.AfterFunc(ctx, func() { _ = g.conn.SetDeadline(time.Now()) })
	p, err := g.awaitWelcome()
	if !stop() && err == nil {
		err = fmt.Errorf("netplay: join: %w", ctx.Err())
	}
	if err != nil {
		return err
	}
	g.p = p
	return g.conn.SetDeadline(time.Time{})
}

func (g *guest) awaitWelcome() (lobby.PlayerNo, error) {
	if err := g.enc.Encode(hello{Version: Version}); err != nil {
		return 0, fmt.Errorf("netplay: send hello: %w", err)
	}
	var hi hello
	if err := g.dec.Decode(&hi); err != nil {
		return 0, fmt.Errorf("netplay: read hello: %w", err)
	}
	if hi.Version != Version {
		return 0, RejectError{Reason: ReasonVersion}
	}
	for {
		var m toGuest
		if err := g.dec.Decode(&m); err != nil {
			return 0, fmt.Errorf("netplay: wait for welcome: %w", err)
		}
		switch m.Kind {
		case gWelcome:
			if m.Player <= lobby.Host {
				return 0, fmt.Errorf("netplay: host gave invalid player %d", m.Player)
			}
			return m.Player, nil
		case gReject:
			return 0, RejectError{Reason: validRejectReason(m.Reason)}
		case gClosed:
			return 0, RejectError{Reason: ReasonHostClosed}
		}
	}
}

func (g *guest) player() lobby.PlayerNo { return g.p }

func (g *guest) updates() []Update {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := g.q
	g.q = nil
	return out
}

func (g *guest) signal() {
	select {
	case g.wake <- struct{}{}:
	default:
	}
}

func (g *guest) sendInput(in sim.Input) {
	g.mu.Lock()
	g.in = in
	changed := in != g.queued
	if changed {
		g.queued = in
		if n := len(g.out); n > 0 && g.out[n-1].Kind == hInput {
			g.out[n-1].Input = in // newer keys replace unsent ones
		} else {
			g.enqueue(toHost{Kind: hInput, Input: in})
		}
	}
	g.mu.Unlock()
	if changed {
		g.signal()
	}
}

func (g *guest) sendLobby(c LobbyCmd) {
	g.mu.Lock()
	g.enqueue(toHost{Kind: hLobby, Lobby: c})
	g.mu.Unlock()
	g.signal()
}

// enqueue adds m unless the guest is leaving or the outbox is full.
// Callers hold mu.
func (g *guest) enqueue(m toHost) {
	if !g.leaving && len(g.out) < maxOutbox {
		g.out = append(g.out, m)
	}
}

func (g *guest) err() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.errv
}

// fail records why the room ended (first reason wins, none after Close)
// and closes the link so both goroutines exit.
func (g *guest) fail(r Reason) {
	g.mu.Lock()
	if g.errv == nil && !g.leaving {
		g.errv = RejectError{Reason: r}
	}
	g.mu.Unlock()
	_ = g.conn.Close()
	g.signal()
}

// close sends Leave and waits for both goroutines; bounded by the write
// deadline (tune.timeout).
func (g *guest) close() error {
	g.once.Do(func() {
		g.mu.Lock()
		g.out = append(g.out, toHost{Kind: hLeave})
		g.leaving = true
		g.mu.Unlock()
		g.signal()
		g.wg.Wait()
	})
	return nil
}
