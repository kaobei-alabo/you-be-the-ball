package play

import (
	"encoding/gob"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// maxConns caps open connections per host, joined or not.
const maxConns = 32

// connState is a host-side connection's stage. Guarded by Host.mu.
type connState int

const (
	csHandshake connState = iota // waiting for hello; not reported
	csJoining                    // MsgJoin reported; waiting for Welcome or Reject
	csWelcomed                   // in the room: gets updates, sends commands and inputs
	csGone                       // rejected, kicked or closing
)

// Host is the room owner's end. C, I and U are the game's command, input
// and update types (see the package comment).
type Host[C any, I comparable, U any] struct {
	ln   net.Listener
	cfg  Config[U]
	wg   sync.WaitGroup
	done chan struct{} // closed by Close

	mu     sync.Mutex
	conns  map[GuestID]*hconn[C, I, U]
	inbox  []Msg[C]
	nextID GuestID
	seq    uint64
	closed bool
}

// hconn is one guest connection. The reader goroutine owns dec, the writer
// owns enc (after the handshake).
type hconn[C any, I comparable, U any] struct {
	id    GuestID
	conn  net.Conn
	enc   *gob.Encoder
	dec   *gob.Decoder
	box   *mailbox[U]
	acked atomic.Uint64 // last input the game took, stamped on updates

	state  connState     // guarded by Host.mu
	silent bool          // guarded by Host.mu: report no MsgLeave
	inputs inputQueue[I] // guarded by Host.mu
}

// Listen serves a room on ln until Close, which also closes ln.
func Listen[C any, I comparable, U any](ln net.Listener, cfg Config[U]) *Host[C, I, U] {
	cfg = cfg.withDefaults()
	h := &Host[C, I, U]{ln: ln, cfg: cfg, done: make(chan struct{}), conns: map[GuestID]*hconn[C, I, U]{}}
	h.wg.Add(1)
	go h.acceptLoop()
	return h
}

// Addr is the listener's address.
func (h *Host[C, I, U]) Addr() net.Addr { return h.ln.Addr() }

// Done is closed when the host closes.
func (h *Host[C, I, U]) Done() <-chan struct{} { return h.done }

func (h *Host[C, I, U]) acceptLoop() {
	defer h.wg.Done()
	for {
		c, err := h.ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || h.isClosed() {
				return
			}
			time.Sleep(10 * time.Millisecond) // transient (e.g. EMFILE): retry
			continue
		}
		h.register(c)
	}
}

func (h *Host[C, I, U]) isClosed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.closed
}

func (h *Host[C, I, U]) register(c net.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || len(h.conns) >= maxConns {
		_ = c.Close()
		return
	}
	h.nextID++
	hc := &hconn[C, I, U]{id: h.nextID, conn: c, enc: gob.NewEncoder(c), dec: gob.NewDecoder(c), box: newMailbox(h.cfg.merge)}
	hc.inputs.max, hc.inputs.target = h.cfg.MaxInputs, inputTarget
	h.conns[hc.id] = hc
	h.wg.Add(1)
	go h.serve(hc)
}

// serve is the reader goroutine: handshake, then messages until the link
// drops or falls silent.
func (h *Host[C, I, U]) serve(c *hconn[C, I, U]) {
	defer h.wg.Done()
	defer h.drop(c)
	if !h.handshake(c) {
		return
	}
	for {
		_ = c.conn.SetReadDeadline(time.Now().Add(h.cfg.Timeout))
		var m toHost[C, I]
		if err := c.dec.Decode(&m); err != nil {
			return // EOF, error or silence: MsgLeave via drop
		}
		if !h.deliver(c, m) {
			return
		}
	}
}

// handshake exchanges hello. A version mismatch is refused here and never
// reported. On success the guest is joining and its writer runs.
func (h *Host[C, I, U]) handshake(c *hconn[C, I, U]) bool {
	_ = c.conn.SetDeadline(time.Now().Add(h.cfg.Timeout))
	if err := c.enc.Encode(hello{Version: h.cfg.Version}); err != nil {
		return false
	}
	var hi hello
	if err := c.dec.Decode(&hi); err != nil {
		return false
	}
	if hi.Version != h.cfg.Version {
		_ = c.enc.Encode(toGuest[U]{Kind: gReject, Reason: ReasonVersion})
		return false
	}
	_ = c.conn.SetDeadline(time.Time{})
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	c.state = csJoining
	h.inbox = append(h.inbox, Msg[C]{Guest: c.id, Kind: MsgJoin, Peer: PeerOf(c.conn)})
	h.wg.Add(1)
	go h.write(c)
	return true
}

// deliver takes one message; false means the guest is leaving. Anything from
// a guest not yet welcomed is dropped.
func (h *Host[C, I, U]) deliver(c *hconn[C, I, U], m toHost[C, I]) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.state != csWelcomed {
		return true
	}
	switch m.Kind {
	case hLeave:
		return false
	case hCmd:
		h.inbox = append(h.inbox, Msg[C]{Guest: c.id, Kind: MsgCmd, Cmd: m.Cmd})
	case hInput:
		c.inputs.push(m.Seq, m.Input)
	}
	return true
}

// drop forgets c, reports MsgLeave unless it was rejected, kicked or the room
// closed, and stops its writer.
func (h *Host[C, I, U]) drop(c *hconn[C, I, U]) {
	_ = c.conn.Close()
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, c.id)
	if c.state != csHandshake && !c.silent {
		h.inbox = append(h.inbox, Msg[C]{Guest: c.id, Kind: MsgLeave})
	}
	c.state = csGone
	c.box.finish(nil)
}

// write is the writer goroutine: it sends mailbox contents, each write
// bounded by Timeout, and closes the connection after the final one.
// welcomed is whether c is in the room; until then the welcome comes first.
func (h *Host[C, I, U]) welcomed(c *hconn[C, I, U]) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return c.state == csWelcomed
}

// write is the writer goroutine. With nothing to send for a Heartbeat it
// sends a beat, so a guest of a host with nothing new (a turn-based game, a
// room's lobby) does not take the quiet for the host being gone.
func (h *Host[C, I, U]) write(c *hconn[C, I, U]) {
	defer h.wg.Done()
	defer c.conn.Close()
	t := time.NewTicker(h.cfg.Heartbeat)
	defer t.Stop()
	sent := false
	for {
		var msgs []toGuest[U]
		final := false
		select {
		case <-c.box.wake:
			msgs, final = c.box.take(c.acked.Load())
		case <-t.C:
			// A beat must never pass the welcome. Welcome marks the guest
			// and queues the welcome under h.mu, so asking before take
			// means a welcomed guest's welcome is already in this take
			// (or went out earlier); asking after could see the mark
			// without the message.
			in := h.welcomed(c)
			msgs, final = c.box.take(c.acked.Load())
			if len(msgs) == 0 && !sent && in {
				msgs = []toGuest[U]{{Kind: gBeat}}
			}
			sent = false
		}
		for _, m := range msgs {
			_ = c.conn.SetWriteDeadline(time.Now().Add(h.cfg.Timeout))
			if err := c.enc.Encode(m); err != nil {
				return // the reader sees the closed conn and reports MsgLeave
			}
			sent = true
		}
		if final {
			return
		}
	}
}

// Poll returns the joins, leaves and commands since the last call, oldest
// first.
func (h *Host[C, I, U]) Poll() []Msg[C] {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := h.inbox
	h.inbox = nil
	return out
}

// Inputs returns each welcomed guest's input for this frame: the next one it
// made, or the last one again when none is waiting. Call it once per frame.
func (h *Host[C, I, U]) Inputs() map[GuestID]I {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make(map[GuestID]I, len(h.conns))
	for id, c := range h.conns {
		if c.state != csWelcomed {
			continue
		}
		in, seq := c.inputs.next()
		if seq > 0 {
			c.acked.Store(seq)
		}
		out[id] = in
	}
	return out
}

// DropInputs discards every guest's queued inputs, as for a frame the game
// does not run (while it is paused). Each guest's newest input stays in use.
func (h *Host[C, I, U]) DropInputs() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.conns {
		if c.state == csWelcomed {
			c.inputs.drop()
			if c.inputs.skipped > 0 {
				c.acked.Store(c.inputs.skipped)
			}
		}
	}
}

// Welcome admits a joining guest as player p.
func (h *Host[C, I, U]) Welcome(id GuestID, p int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.conns[id]
	if c == nil || c.state != csJoining {
		return
	}
	c.state = csWelcomed
	c.box.push(toGuest[U]{Kind: gWelcome, Player: p})
}

// Reject turns a joining guest away and closes its connection.
func (h *Host[C, I, U]) Reject(id GuestID, r Reason) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.conns[id]
	if c == nil || c.state != csJoining {
		return
	}
	c.state, c.silent = csGone, true
	c.box.finish(&toGuest[U]{Kind: gReject, Reason: r})
}

// Kick drops a welcomed guest (no MsgLeave is reported for it).
func (h *Host[C, I, U]) Kick(id GuestID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.conns[id]
	if c == nil || c.state != csWelcomed {
		return
	}
	c.state, c.silent = csGone, true
	c.box.finish(nil)
}

// Dismiss drops a welcomed guest and tells it why (no MsgLeave is reported
// for it): its Err is a RejectError with r, not ReasonHostLost, so it does
// not mistake being sent away for the host being gone.
func (h *Host[C, I, U]) Dismiss(id GuestID, r Reason) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.conns[id]
	if c == nil || c.state != csWelcomed {
		return
	}
	c.state, c.silent = csGone, true
	c.box.finish(&toGuest[U]{Kind: gClosed, Reason: r})
}

// Broadcast queues u for every welcomed guest. A guest whose writer is still
// busy gets only the newest update, with the skipped ones folded in by
// Config.Merge. u must not be changed afterwards.
func (h *Host[C, I, U]) Broadcast(u U) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.seq++
	for _, c := range h.conns {
		if c.state == csWelcomed {
			c.box.putUpdate(h.seq, u)
		}
	}
}

// Close sends every guest the last update not yet sent, then tells them
// ReasonHostClosed, closes the listener and waits for
// every goroutine; it is bounded by Timeout for the final messages.
func (h *Host[C, I, U]) Close() error {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil
	}
	h.closed = true
	for _, c := range h.conns {
		c.silent = true
		if c.state == csHandshake {
			_ = c.conn.Close() // no writer yet
			continue
		}
		c.box.close(&toGuest[U]{Kind: gClosed, Reason: ReasonHostClosed})
	}
	h.mu.Unlock()
	err := h.ln.Close()
	close(h.done)
	h.wg.Wait()
	if err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("play: close listener: %w", err)
	}
	return nil
}
