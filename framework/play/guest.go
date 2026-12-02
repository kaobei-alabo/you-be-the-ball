package play

import (
	"context"
	"encoding/gob"
	"fmt"
	"net"
	"sync"
	"time"
)

// maxOutbox caps queued guest → host messages; at one input a frame the
// writer empties it far faster.
const maxOutbox = 256

// maxFrames is how many updates a guest keeps between Updates calls; the
// oldest are folded into the next by Config.Merge.
const maxFrames = 120

// Guest is a joined player's end.
type Guest[C any, I comparable, U any] struct {
	conn   net.Conn
	enc    *gob.Encoder
	dec    *gob.Decoder
	cfg    Config[U]
	player int
	wake   chan struct{}
	wg     sync.WaitGroup
	once   sync.Once

	mu      sync.Mutex
	frames  []Frame[U]
	out     []toHost[C, I]
	seq     uint64 // last input numbered
	last    I      // last input, resent as heartbeat
	errv    error
	leaving bool
}

// Join exchanges hello over c and waits for Welcome, bounded by ctx and
// Config.Timeout. A refusal returns a RejectError; on failure c is closed.
func Join[C any, I comparable, U any](ctx context.Context, c net.Conn, cfg Config[U]) (*Guest[C, I, U], error) {
	cfg = cfg.withDefaults()
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	g := &Guest[C, I, U]{conn: c, enc: gob.NewEncoder(c), dec: gob.NewDecoder(c), cfg: cfg, wake: make(chan struct{}, 1)}
	if err := g.handshake(ctx); err != nil {
		_ = c.Close()
		return nil, err
	}
	g.wg.Add(2)
	go g.readLoop()
	go g.writeLoop()
	return g, nil
}

func (g *Guest[C, I, U]) handshake(ctx context.Context) error {
	if dl, ok := ctx.Deadline(); ok {
		_ = g.conn.SetDeadline(dl)
	}
	stop := context.AfterFunc(ctx, func() { _ = g.conn.SetDeadline(time.Now()) })
	p, err := g.awaitWelcome()
	if !stop() && err == nil {
		err = fmt.Errorf("play: join: %w", ctx.Err())
	}
	if err != nil {
		return err
	}
	g.player = p
	return g.conn.SetDeadline(time.Time{})
}

func (g *Guest[C, I, U]) awaitWelcome() (int, error) {
	if err := g.enc.Encode(hello{Version: g.cfg.Version}); err != nil {
		return 0, fmt.Errorf("play: send hello: %w", err)
	}
	var hi hello
	if err := g.dec.Decode(&hi); err != nil {
		return 0, fmt.Errorf("play: read hello: %w", err)
	}
	if hi.Version != g.cfg.Version {
		return 0, RejectError{Reason: ReasonVersion}
	}
	for {
		var m toGuest[U]
		if err := g.dec.Decode(&m); err != nil {
			return 0, fmt.Errorf("play: wait for welcome: %w", err)
		}
		switch m.Kind {
		case gWelcome:
			return m.Player, nil
		case gReject:
			return 0, RejectError{Reason: m.Reason}
		case gClosed:
			return 0, RejectError{Reason: ReasonHostClosed}
		}
	}
}

// readLoop receives host messages until the room ends.
func (g *Guest[C, I, U]) readLoop() {
	defer g.wg.Done()
	for {
		_ = g.conn.SetReadDeadline(time.Now().Add(g.cfg.Timeout))
		var m toGuest[U]
		if err := g.dec.Decode(&m); err != nil {
			g.fail(ReasonHostLost) // silence, EOF or a broken link
			return
		}
		switch m.Kind {
		case gUpdate:
			if m.Update != nil && (g.cfg.Valid == nil || g.cfg.Valid(*m.Update)) {
				g.mu.Lock()
				g.frames = g.pushFrame(g.frames, Frame[U]{Seq: m.Seq, Acked: m.Acked, Update: *m.Update})
				g.mu.Unlock()
			}
		case gClosed:
			r := m.Reason
			if r == ReasonNone {
				r = ReasonHostClosed
			}
			g.fail(r)
			return
		}
	}
}

// pushFrame appends f, keeping at most maxFrames; a dropped frame is folded
// into the oldest one kept.
func (g *Guest[C, I, U]) pushFrame(q []Frame[U], f Frame[U]) []Frame[U] {
	q = append(q, f)
	if len(q) <= maxFrames {
		return q
	}
	kept := append([]Frame[U](nil), q[1:]...)
	kept[0].Update = g.cfg.merge(q[0].Update, kept[0].Update)
	return kept
}

// writeLoop sends queued messages when woken, and the last input again when
// a heartbeat passes with nothing sent. It exits after Leave or a failure.
func (g *Guest[C, I, U]) writeLoop() {
	defer g.wg.Done()
	defer g.conn.Close()
	t := time.NewTicker(g.cfg.Heartbeat)
	defer t.Stop()
	sent := false
	for {
		beat := false
		select {
		case <-g.wake:
		case <-t.C:
			beat = !sent
			sent = false
		}
		msgs, done := g.takeOut(beat)
		for _, m := range msgs {
			_ = g.conn.SetWriteDeadline(time.Now().Add(g.cfg.Timeout))
			if err := g.enc.Encode(m); err != nil {
				g.fail(ReasonHostLost)
				return
			}
			sent = true
		}
		if done {
			return
		}
	}
}

func (g *Guest[C, I, U]) takeOut(beat bool) (msgs []toHost[C, I], done bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	msgs, g.out = g.out, nil
	if beat && len(msgs) == 0 && !g.leaving {
		msgs = []toHost[C, I]{{Kind: hInput, Seq: g.seq, Input: g.last}} // the host ignores the repeat
	}
	return msgs, g.leaving || g.errv != nil
}

func (g *Guest[C, I, U]) signal() {
	select {
	case g.wake <- struct{}{}:
	default:
	}
}

func (g *Guest[C, I, U]) enqueue(m toHost[C, I]) {
	g.mu.Lock()
	if !g.leaving && len(g.out) < maxOutbox {
		g.out = append(g.out, m)
	}
	g.mu.Unlock()
	g.signal()
}

// Player is the number the host gave this guest.
func (g *Guest[C, I, U]) Player() int { return g.player }

// Input sends this frame's input. Call it once per frame, even when nothing
// changed: the host takes one per frame, in order.
func (g *Guest[C, I, U]) Input(in I) {
	g.mu.Lock()
	g.seq++
	seq := g.seq
	g.last = in
	g.mu.Unlock()
	g.enqueue(toHost[C, I]{Kind: hInput, Seq: seq, Input: in})
}

// LastInput is the number of the last input sent (compare Frame.Acked).
func (g *Guest[C, I, U]) LastInput() uint64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.seq
}

// Send queues a command.
func (g *Guest[C, I, U]) Send(c C) { g.enqueue(toHost[C, I]{Kind: hCmd, Cmd: c}) }

// Updates returns every update received since the last call, oldest first.
func (g *Guest[C, I, U]) Updates() []Frame[U] {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := g.frames
	g.frames = nil
	return out
}

// Err is nil while connected, then a RejectError (ReasonHostClosed or
// ReasonHostLost) forever after.
func (g *Guest[C, I, U]) Err() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.errv
}

// fail records why the room ended (first reason wins, none after Close) and
// closes the link so both goroutines exit.
func (g *Guest[C, I, U]) fail(r Reason) {
	g.mu.Lock()
	if g.errv == nil && !g.leaving {
		g.errv = RejectError{Reason: r}
	}
	g.mu.Unlock()
	_ = g.conn.Close()
	g.signal()
}

// Close leaves the room (the host sees MsgLeave) and waits for both
// goroutines; bounded by Timeout.
func (g *Guest[C, I, U]) Close() error {
	g.once.Do(func() {
		g.mu.Lock()
		g.out = append(g.out, toHost[C, I]{Kind: hLeave})
		g.leaving = true
		g.mu.Unlock()
		g.signal()
		g.wg.Wait()
	})
	return nil
}
