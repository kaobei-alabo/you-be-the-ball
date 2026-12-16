package main

import (
	"context"
	"math/rand/v2"
	"net"
	"sync"
	"time"
)

// links are the match's links on 127.0.0.1, with -lag and -jitter added to
// what every guest sends and receives (each way), so a guest's screen can
// be seen as over Wi-Fi. Order is kept, as TCP keeps it.
type links struct {
	ln          net.Listener
	lag, jitter time.Duration
	seed        uint64
}

func (l *links) Listen() net.Listener {
	if l.lag == 0 && l.jitter == 0 {
		return l.ln
	}
	return lagListener{l.ln, l}
}

func (l *links) Dial(ctx context.Context, _ string) (net.Conn, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", l.ln.Addr().String())
	if err != nil || (l.lag == 0 && l.jitter == 0) {
		return c, err
	}
	return newLagConn(c, l), nil
}

type lagListener struct {
	net.Listener
	l *links
}

func (ll lagListener) Accept() (net.Conn, error) {
	c, err := ll.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return newLagConn(c, ll.l), nil
}

// lagConn delays its writes: each is sent lag plus up to jitter after it
// was made, never before the one written ahead of it.
type lagConn struct {
	net.Conn
	q      chan packet
	mu     sync.Mutex
	closed bool
	last   time.Time
	lag    time.Duration
	jit    time.Duration
	r      *rand.Rand
}

type packet struct {
	b   []byte
	due time.Time
}

func newLagConn(c net.Conn, l *links) *lagConn {
	lc := &lagConn{Conn: c, q: make(chan packet, 4096), lag: l.lag, jit: l.jitter,
		r: rand.New(rand.NewPCG(l.seed, uint64(time.Now().UnixNano())))}
	go lc.send()
	return lc
}

func (c *lagConn) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return 0, net.ErrClosed
	}
	due := time.Now().Add(c.lag)
	if c.jit > 0 {
		due = due.Add(time.Duration(c.r.Int64N(int64(c.jit))))
	}
	if due.Before(c.last) {
		due = c.last
	}
	c.last = due
	// Never block while holding mu: a full queue (the far end stopped
	// reading) fails the write, so Close can always take the lock.
	select {
	case c.q <- packet{b: append([]byte(nil), b...), due: due}:
		return len(b), nil
	default:
		return 0, net.ErrClosed
	}
}

// send writes the queued packets when they are due. After a failed write
// it keeps draining the queue (dropping what is in it) until Close, so a
// writer is never left waiting on it.
func (c *lagConn) send() {
	failed := false
	for p := range c.q {
		if failed {
			continue
		}
		if d := time.Until(p.due); d > 0 {
			time.Sleep(d)
		}
		if _, err := c.Conn.Write(p.b); err != nil {
			failed = true
		}
	}
}

func (c *lagConn) Close() error {
	c.mu.Lock()
	if !c.closed {
		c.closed = true
		close(c.q)
	}
	c.mu.Unlock()
	return c.Conn.Close()
}
