package netplay

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
)

const defaultBroadcast = "255.255.255.255"

// host owns the listener, every guest connection and the announcer.
// Everything below mu is guarded by it.
type host struct {
	ln   net.Listener
	tune tuning
	wg   sync.WaitGroup
	done chan struct{} // closed by close(); stops the announcer

	mu     sync.Mutex
	conns  map[GuestID]*hconn
	inbox  []GuestMsg
	nextID GuestID
	seq    uint64
	ann    Announce
	closed bool
}

func listen(cfg HostConfig) (*Host, error) {
	ln := cfg.Listener
	if ln == nil {
		addr := cfg.Addr
		if addr == "" {
			addr = ":" + strconv.Itoa(Port)
		}
		var err error
		if ln, err = net.Listen("tcp", addr); err != nil {
			return nil, fmt.Errorf("netplay: listen %s: %w", addr, err)
		}
	}
	h := &host{ln: ln, tune: tune, done: make(chan struct{}), conns: map[GuestID]*hconn{}}
	if err := h.startAnnouncer(cfg.Broadcast); err != nil {
		_ = ln.Close()
		return nil, err
	}
	h.wg.Add(1)
	go h.acceptLoop()
	return &Host{impl: h}, nil
}

func (h *host) addr() net.Addr { return h.ln.Addr() }

func (h *host) acceptLoop() {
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

func (h *host) isClosed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.closed
}

// register tracks a fresh connection and starts its reader.
func (h *host) register(c net.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || len(h.conns) >= maxConns {
		_ = c.Close()
		return
	}
	h.nextID++
	hc := newHconn(h.nextID, c)
	h.conns[hc.id] = hc
	h.wg.Add(1)
	go h.serve(hc)
}

func (h *host) poll() []GuestMsg {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := h.inbox
	h.inbox = nil
	return out
}

func (h *host) welcome(id GuestID, p lobby.PlayerNo) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.conns[id]
	if c == nil || c.state != csJoining {
		return
	}
	c.state = csWelcomed
	c.box.push(toGuest{Kind: gWelcome, Player: p})
}

func (h *host) reject(id GuestID, r Reason) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.conns[id]
	if c == nil || c.state != csJoining {
		return
	}
	c.state, c.silent = csGone, true
	c.box.finish(&toGuest{Kind: gReject, Reason: r})
}

func (h *host) kick(id GuestID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.conns[id]
	if c == nil || c.state != csWelcomed {
		return
	}
	c.state, c.silent = csGone, true
	c.box.finish(nil)
}

func (h *host) broadcast(u Update) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.seq++
	u.Seq = h.seq
	for _, c := range h.conns {
		if c.state == csWelcomed {
			c.box.putUpdate(u)
		}
	}
}

func (h *host) setAnnounce(a Announce) {
	h.mu.Lock()
	h.ann = a
	h.mu.Unlock()
}

func (h *host) announce() Announce {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.ann
}

// close tells every guest ReasonHostClosed and waits for all goroutines.
// It is bounded by the write deadline (tune.timeout) of the final messages.
func (h *host) close() error {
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
		c.box.finish(&toGuest{Kind: gClosed, Reason: ReasonHostClosed})
	}
	h.mu.Unlock()
	err := h.ln.Close()
	close(h.done)
	h.wg.Wait()
	if err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("netplay: close listener: %w", err)
	}
	return nil
}
