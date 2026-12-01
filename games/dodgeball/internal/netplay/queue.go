package netplay

import (
	"slices"
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// cloneMatch deep-copies m so the copy shares no slice with the caller.
func cloneMatch(m *MatchView, events []sim.Event) *MatchView {
	return &MatchView{
		State:  m.State.Clone(),
		Events: events,
		Chars:  slices.Clone(m.Chars),
		Seats:  slices.Clone(m.Seats),
	}
}

// mergeUpdate folds u into a still-pending update: u's Screen, Lobby and
// match state win, and u's Events go after the pending ones. A nil pending
// just copies u. Neither argument is modified.
func mergeUpdate(pending *Update, u Update) *Update {
	out := u
	if u.Match == nil {
		return &out
	}
	var prev []sim.Event
	if pending != nil && pending.Match != nil {
		prev = pending.Match.Events
	}
	out.Match = cloneMatch(u.Match, slices.Concat(prev, u.Match.Events))
	return &out
}

// pushUpdate appends u to q, keeping at most max entries. Dropped entries
// hand their Events to the oldest entry kept, so no sound or effect is lost.
func pushUpdate(q []Update, u Update, max int) []Update {
	q = append(q, u)
	if len(q) <= max {
		return q
	}
	dropped := q[0]
	kept := slices.Clone(q[1:])
	if dropped.Match != nil && kept[0].Match != nil {
		m := *kept[0].Match
		m.Events = slices.Concat(dropped.Match.Events, m.Events)
		kept[0].Match = &m
	}
	return kept
}

// mailbox is a host → guest outbox: control messages in order, then the
// newest Update. finish marks the last message; after it the writer closes
// the connection and later puts are ignored.
type mailbox struct {
	mu    sync.Mutex
	ctrl  []toGuest
	upd   *Update
	final bool
	wake  chan struct{}
}

func newMailbox() *mailbox { return &mailbox{wake: make(chan struct{}, 1)} }

func (m *mailbox) signal() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

func (m *mailbox) push(msg toGuest) {
	m.mu.Lock()
	if !m.final {
		m.ctrl = append(m.ctrl, msg)
	}
	m.mu.Unlock()
	m.signal()
}

func (m *mailbox) putUpdate(u Update) {
	m.mu.Lock()
	if !m.final {
		m.upd = mergeUpdate(m.upd, u)
	}
	m.mu.Unlock()
	m.signal()
}

// finish queues last (if any) as the final message. Pending updates are
// discarded: the guest is leaving.
func (m *mailbox) finish(last *toGuest) {
	m.mu.Lock()
	if !m.final {
		m.final, m.upd = true, nil
		if last != nil {
			m.ctrl = append(m.ctrl, *last)
		}
	}
	m.mu.Unlock()
	m.signal()
}

// take empties the mailbox.
func (m *mailbox) take() (msgs []toGuest, final bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	msgs, m.ctrl = m.ctrl, nil
	if m.upd != nil {
		msgs = append(msgs, toGuest{Kind: gUpdate, Update: m.upd})
		m.upd = nil
	}
	return msgs, m.final
}
