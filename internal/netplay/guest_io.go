package netplay

import "time"

// readLoop receives host messages until the room ends.
func (g *guest) readLoop() {
	defer g.wg.Done()
	for {
		_ = g.conn.SetReadDeadline(time.Now().Add(g.tune.timeout))
		var m toGuest
		if err := g.dec.Decode(&m); err != nil {
			g.fail(ReasonHostLost) // silence, EOF or a broken link
			return
		}
		switch m.Kind {
		case gUpdate:
			if validUpdate(m.Update) {
				g.mu.Lock()
				g.q = pushUpdate(g.q, *m.Update, maxUpdates)
				g.mu.Unlock()
			}
		case gClosed:
			g.fail(ReasonHostClosed)
			return
		}
	}
}

// writeLoop sends queued messages when woken and the current input every
// heartbeat. It exits after sending Leave or when the link fails.
func (g *guest) writeLoop() {
	defer g.wg.Done()
	defer g.conn.Close()
	t := time.NewTicker(g.tune.heartbeat)
	defer t.Stop()
	for {
		beat := false
		select {
		case <-g.wake:
		case <-t.C:
			beat = true
		}
		msgs, done := g.takeOut(beat)
		for _, m := range msgs {
			_ = g.conn.SetWriteDeadline(time.Now().Add(g.tune.timeout))
			if err := g.enc.Encode(m); err != nil {
				g.fail(ReasonHostLost)
				return
			}
		}
		if done {
			return
		}
	}
}

// takeOut empties the outbox; on a heartbeat with nothing queued it sends
// the current input. done means stop after these messages.
func (g *guest) takeOut(beat bool) (msgs []toHost, done bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	msgs, g.out = g.out, nil
	if beat && len(msgs) == 0 && !g.leaving {
		msgs = []toHost{{Kind: hInput, Input: g.in}}
	}
	return msgs, g.leaving || g.errv != nil
}
