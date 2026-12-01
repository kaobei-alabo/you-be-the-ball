package netplay

import (
	"encoding/gob"
	"net"
	"time"
)

// connState is a host-side connection's stage. Guarded by host.mu.
type connState int

const (
	csHandshake connState = iota // waiting for hello; not reported
	csJoining                    // MsgJoin reported; waiting for Welcome/Reject
	csWelcomed                   // in the room: gets updates, sends commands
	csGone                       // rejected or kicked; closing
)

// hconn is one guest connection on the host. The reader goroutine owns dec,
// the writer goroutine owns enc (after the handshake).
type hconn struct {
	id   GuestID
	conn net.Conn
	enc  *gob.Encoder
	dec  *gob.Decoder
	box  *mailbox

	state  connState // guarded by host.mu
	silent bool      // guarded by host.mu: report no MsgLeave
}

func newHconn(id GuestID, c net.Conn) *hconn {
	return &hconn{id: id, conn: c, enc: gob.NewEncoder(c), dec: gob.NewDecoder(c), box: newMailbox()}
}

// serve is the reader goroutine: handshake, then commands until the link
// drops or times out.
func (h *host) serve(c *hconn) {
	defer h.wg.Done()
	defer h.drop(c)
	if !h.handshake(c) {
		return
	}
	for {
		_ = c.conn.SetReadDeadline(time.Now().Add(h.tune.timeout))
		var m toHost
		if err := c.dec.Decode(&m); err != nil {
			return // EOF, error or timeout: MsgLeave via drop
		}
		if !h.deliver(c, m) {
			return
		}
	}
}

// handshake exchanges hello. A version mismatch is rejected here and never
// reported. On success the guest is joining and its writer runs.
func (h *host) handshake(c *hconn) bool {
	_ = c.conn.SetDeadline(time.Now().Add(h.tune.timeout))
	if err := c.enc.Encode(hello{Version: Version}); err != nil {
		return false
	}
	var hi hello
	if err := c.dec.Decode(&hi); err != nil {
		return false
	}
	if hi.Version != Version {
		_ = c.enc.Encode(toGuest{Kind: gReject, Reason: ReasonVersion})
		return false
	}
	_ = c.conn.SetDeadline(time.Time{})
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	c.state = csJoining
	h.inbox = append(h.inbox, GuestMsg{Guest: c.id, Kind: MsgJoin})
	h.wg.Add(1)
	go h.write(c)
	return true
}

// deliver queues one valid command; false means the guest is leaving.
// Anything from a guest that is not welcomed is dropped.
func (h *host) deliver(c *hconn, m toHost) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.state != csWelcomed {
		return true
	}
	switch m.Kind {
	case hLeave:
		return false
	case hLobby:
		if validLobbyCmd(m.Lobby) {
			h.inbox = append(h.inbox, GuestMsg{Guest: c.id, Kind: MsgLobby, Lobby: m.Lobby})
		}
	case hInput:
		h.inbox = append(h.inbox, GuestMsg{Guest: c.id, Kind: MsgInput, Input: m.Input})
	}
	return true
}

// drop forgets c, reports MsgLeave unless it was rejected, kicked or the
// room closed, and stops its writer.
func (h *host) drop(c *hconn) {
	_ = c.conn.Close()
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, c.id)
	if c.state != csHandshake && !c.silent {
		h.inbox = append(h.inbox, GuestMsg{Guest: c.id, Kind: MsgLeave})
	}
	c.state = csGone
	c.box.finish(nil)
}

// write is the writer goroutine: it sends mailbox contents, each write
// bounded by the timeout, and closes the connection after the final one.
func (h *host) write(c *hconn) {
	defer h.wg.Done()
	defer c.conn.Close()
	for range c.box.wake {
		msgs, final := c.box.take()
		for _, m := range msgs {
			_ = c.conn.SetWriteDeadline(time.Now().Add(h.tune.timeout))
			if err := c.enc.Encode(m); err != nil {
				return // the reader sees the closed conn and reports MsgLeave
			}
		}
		if final {
			return
		}
	}
}
