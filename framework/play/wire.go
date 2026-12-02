package play

import "sync"

// hello is the first message in each direction.
type hello struct{ Version string }

// hostKind tags a guest → host message. The zero value is invalid.
type hostKind int

const (
	hNone hostKind = iota
	hCmd
	hInput
	hLeave
)

type toHost[C, I any] struct {
	Kind  hostKind
	Cmd   C
	Seq   uint64 // hInput: numbers a guest's inputs from 1
	Input I
}

// guestKind tags a host → guest message. The zero value is invalid.
type guestKind int

const (
	gNone guestKind = iota
	gWelcome
	gReject
	gUpdate
	gClosed
	gBeat // nothing new: the host is still there
)

type toGuest[U any] struct {
	Kind   guestKind
	Player int    // gWelcome
	Reason Reason // gReject, gClosed
	Seq    uint64 // gUpdate
	Acked  uint64 // gUpdate
	Update *U     // gUpdate
}

// mailbox is a host → guest outbox: control messages in order, then the
// newest update (skipped ones folded in by merge). finish marks the last
// message; after it the writer closes the connection and puts are ignored.
type mailbox[U any] struct {
	merge func(older, newer U) U

	mu    sync.Mutex
	ctrl  []toGuest[U]
	upd   *U
	seq   uint64
	final bool
	wake  chan struct{}
}

func newMailbox[U any](merge func(older, newer U) U) *mailbox[U] {
	return &mailbox[U]{merge: merge, wake: make(chan struct{}, 1)}
}

func (m *mailbox[U]) signal() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

func (m *mailbox[U]) push(msg toGuest[U]) {
	m.mu.Lock()
	if !m.final {
		m.ctrl = append(m.ctrl, msg)
	}
	m.mu.Unlock()
	m.signal()
}

func (m *mailbox[U]) putUpdate(seq uint64, u U) {
	m.mu.Lock()
	if !m.final {
		if m.upd != nil {
			u = m.merge(*m.upd, u)
		}
		m.upd, m.seq = &u, seq
	}
	m.mu.Unlock()
	m.signal()
}

// finish queues last (if any) as the final message; a pending update is
// dropped: the guest is leaving.
func (m *mailbox[U]) finish(last *toGuest[U]) { m.end(last, false) }

// close is finish for a room that ends: the pending update goes first, so
// every guest leaves with the last of the game, which one of them may host
// on from.
func (m *mailbox[U]) close(last *toGuest[U]) { m.end(last, true) }

func (m *mailbox[U]) end(last *toGuest[U], keep bool) {
	m.mu.Lock()
	if !m.final {
		if keep && m.upd != nil {
			m.ctrl = append(m.ctrl, toGuest[U]{Kind: gUpdate, Seq: m.seq, Update: m.upd})
		}
		m.final, m.upd = true, nil
		if last != nil {
			m.ctrl = append(m.ctrl, *last)
		}
	}
	m.mu.Unlock()
	m.signal()
}

// take empties the mailbox; acked is stamped on the update now, so it is as
// fresh as possible.
func (m *mailbox[U]) take(acked uint64) (msgs []toGuest[U], final bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	msgs, m.ctrl = m.ctrl, nil
	if m.upd != nil {
		msgs = append(msgs, toGuest[U]{Kind: gUpdate, Seq: m.seq, Acked: acked, Update: m.upd})
		m.upd = nil
	}
	return msgs, m.final
}

// seqInput is one queued input.
type seqInput[I comparable] struct {
	seq uint64
	in  I
}

// inputQueue holds a guest's inputs on the host until the game takes one per
// frame. Inputs arrive in bursts on Wi-Fi, so taking only the newest would
// lose a key pressed and released between two frames.
//
// A queue that stays long adds a frame of delay per entry, so when it holds
// more than target, runs of equal inputs are collapsed into one (an unchanged
// input carries no press or release, so nothing a game could react to is
// lost). Only if that is not enough are the oldest inputs dropped.
type inputQueue[I comparable] struct {
	q       []seqInput[I]
	cur     I      // the input the game last took; held until a new one comes
	last    uint64 // highest seq queued
	skipped uint64 // highest seq collapsed into cur and not yet reported
	max     int
	target  int
}

const inputTarget = 2

func (q *inputQueue[I]) push(seq uint64, in I) {
	if seq <= q.last {
		return // a heartbeat repeat or a stale input
	}
	q.last = seq
	q.q = append(q.q, seqInput[I]{seq, in})
	if len(q.q) > q.max {
		q.compact()
		if n := len(q.q); n > q.max {
			q.q = append(q.q[:0], q.q[n-q.max:]...)
		}
	}
}

// next returns the input for this frame and the seq it consumed (0: none new).
func (q *inputQueue[I]) next() (I, uint64) {
	if len(q.q) > q.target {
		q.compact()
	}
	if len(q.q) == 0 {
		seq := q.skipped
		q.skipped = 0
		return q.cur, seq
	}
	e := q.q[0]
	q.q = q.q[1:]
	q.cur, q.skipped = e.in, 0
	return e.in, e.seq
}

// drop discards the queued inputs: the newest becomes the input in use, so
// keys still held are held, but nothing pressed meanwhile plays out.
func (q *inputQueue[I]) drop() {
	if n := len(q.q); n > 0 {
		q.cur, q.skipped = q.q[n-1].in, q.q[n-1].seq
		q.q = q.q[:0]
	}
}

// compact collapses each run of equal inputs into its last entry, and drops
// a leading run equal to the input already in use.
func (q *inputQueue[I]) compact() {
	out := q.q[:0]
	prev := q.cur
	for _, e := range q.q {
		switch {
		case e.in != prev:
			out = append(out, e)
			prev = e.in
		case len(out) > 0:
			out[len(out)-1].seq = e.seq // same as the kept one: it stands for both
		default:
			q.skipped = e.seq // same as the input already in use
		}
	}
	q.q = out
}
