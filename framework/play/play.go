// Package play carries a host-authoritative game over any net.Conn: the host
// runs the game, guests send it commands and one input per frame, and the
// host sends every guest the newest update. It knows nothing of the game: C
// (commands, e.g. lobby choices), I (one frame's input, e.g. held keys) and U
// (what the host shows, e.g. the game state) are the game's own types.
//
// Inputs are a queue, not a latest value: the host hands the game one input
// per guest per frame, in the order the guest made them, so a key pressed and
// released between two host frames is still seen [spec D15]. Each update says
// which of the guest's inputs the host has used (Frame.Acked), which a guest
// needs to predict its own moves later.
//
// Every method is safe for concurrent use and never blocks on the network:
// writes go through per-connection writer goroutines and reads are collected
// for Poll, Inputs and Updates.
package play

import (
	"strconv"
	"time"
)

// Config is shared by a host and its guests. Zero durations take defaults.
type Config[U any] struct {
	// Version must match on both ends; bump it when C, I or U change.
	Version string
	// Timeout: either side treats a connection silent this long as dropped.
	Timeout time.Duration
	// Heartbeat: a guest resends its latest input, and a host with nothing
	// new sends a beat, at least this often; Timeout must be several times
	// longer.
	Heartbeat time.Duration
	// MaxInputs caps a guest's queued inputs on the host (see inputQueue).
	MaxInputs int
	// Merge folds an update that will not be shown into the next one, e.g.
	// to keep its sound events. Nil keeps only the newer update.
	Merge func(older, newer U) U
	// Valid, if set, drops untrusted updates a guest receives.
	Valid func(U) bool
}

const (
	DefaultTimeout   = 3 * time.Second
	DefaultHeartbeat = 500 * time.Millisecond
	DefaultMaxInputs = 8
)

func (c Config[U]) withDefaults() Config[U] {
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.Heartbeat <= 0 {
		c.Heartbeat = DefaultHeartbeat
	}
	if c.MaxInputs <= 0 {
		c.MaxInputs = DefaultMaxInputs
	}
	return c
}

func (c Config[U]) merge(older, newer U) U {
	if c.Merge == nil {
		return newer
	}
	return c.Merge(older, newer)
}

// GuestID identifies one accepted connection for its whole life.
type GuestID uint64

// MsgKind tells what a Msg carries.
type MsgKind int

const (
	MsgJoin  MsgKind = iota // handshake done; answer with Welcome or Reject
	MsgLeave                // the guest left, was dropped or timed out; nothing follows
	MsgCmd                  // Cmd is set
)

// Msg is one thing a guest did, in arrival order per guest.
type Msg[C any] struct {
	Guest GuestID
	Kind  MsgKind
	Cmd   C
	// Peer, on MsgJoin, is the guest's identity as authenticated by its link
	// (see PeerOf), or "" when the link cannot tell.
	Peer string
}

// Frame is one update as a guest receives it.
type Frame[U any] struct {
	Seq    uint64 // increases by one per Broadcast; a slow guest skips some
	Acked  uint64 // the last of this guest's inputs the host had used
	Update U
}

// Reason says why a guest was turned away or its room ended. Games define
// their own reasons from ReasonGame up.
type Reason int

const (
	ReasonNone       Reason = iota
	ReasonVersion           // Version differs
	ReasonHostClosed        // the host closed the room on purpose
	ReasonHostLost          // the host went silent for Timeout or the link broke
	ReasonKicked            // the host sent this guest away (Dismiss)
	ReasonGame       Reason = 100
)

// RejectError is returned by Join and Guest.Err for a Reason.
type RejectError struct{ Reason Reason }

func (e RejectError) Error() string {
	switch e.Reason {
	case ReasonVersion:
		return "play: version mismatch"
	case ReasonHostClosed:
		return "play: host closed the room"
	case ReasonHostLost:
		return "play: host lost"
	case ReasonKicked:
		return "play: sent away by the host"
	}
	return "play: rejected (" + strconv.Itoa(int(e.Reason)) + ")"
}
