// Package netplay carries a host-authoritative LAN game [spec 19]: guests
// send keys and lobby commands, the host runs the sim and sends every guest
// the latest state plus the events since its last update. It uses only the
// standard library: TCP for play, UDP broadcast to find rooms.
//
// Every method here is safe to call from the ebiten Update goroutine and
// never blocks on the network: sends go to per-connection writer goroutines,
// receives are collected and handed out by Poll / Updates.
//
// CONTRACT (2026-11-29): the exported API below is fixed. Implement it in
// sibling files; do not change signatures without updating docs/plans.
package netplay

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Port is the default TCP (play) and UDP (discovery) port [spec 19.3].
const Port = 42043

// Version must match on both ends; bump it whenever the wire format changes.
const Version = "ybtb-lan-1"

// Timeout: either side treats a connection silent this long as dropped.
const Timeout = 3 * time.Second

// Heartbeat: a guest resends its input at least this often, and the host's
// updates (sent every tick) keep the other direction alive.
const Heartbeat = 500 * time.Millisecond

// Screen is what the host is showing; guests follow it.
type Screen int

const (
	ScreenLobby Screen = iota
	ScreenPlay
	ScreenPause
	ScreenResults
)

// Seat says which actor a human plays in the current match.
type Seat struct {
	Actor  sim.ActorID
	Player lobby.PlayerNo
}

// MatchView is the match part of an Update.
type MatchView struct {
	State  sim.State
	Events []sim.Event // every event since the previous Update this guest received
	Chars  []string    // character id per ActorID (lobby.Match.Chars)
	Seats  []Seat      // humans only, host included
}

// Update is one host → guest message. Lobby is always set; Match is nil
// while Screen == ScreenLobby.
type Update struct {
	Seq    uint64 // increases by one per Broadcast; guests may see gaps
	Screen Screen
	Lobby  lobby.State
	Match  *MatchView
}

// LobbyOp is a guest's lobby command [spec 18.5].
type LobbyOp int

const (
	OpCycle    LobbyOp = iota // lobby.Cycle(Dir)
	OpSetReady                // lobby.SetReady(Ready)
)

// LobbyCmd is sent by a guest and applied by the host in arrival order.
type LobbyCmd struct {
	Op    LobbyOp
	Dir   int
	Ready bool
}

// Reason says why a guest was turned away or its room ended.
type Reason int

const (
	ReasonNone       Reason = iota
	ReasonFull              // no computer seat left
	ReasonInMatch           // the host is not in the lobby
	ReasonVersion           // Hello.Version differs
	ReasonHostClosed        // the host closed the room on purpose
	ReasonHostLost          // the host went silent (Timeout) or the TCP link broke
)

// RejectError is returned by Dial and Guest.Err for a Reason.
type RejectError struct{ Reason Reason }

func (e RejectError) Error() string { return "netplay: " + e.Reason.String() }

// String is for logs; the UI picks its own Chinese text per Reason.
func (r Reason) String() string {
	switch r {
	case ReasonFull:
		return "room full"
	case ReasonInMatch:
		return "match in progress"
	case ReasonVersion:
		return "version mismatch"
	case ReasonHostClosed:
		return "host closed the room"
	case ReasonHostLost:
		return "host lost"
	}
	return "none"
}

// ErrNotImplemented marks contract stubs.
var ErrNotImplemented = errors.New("netplay: not implemented")

// ---- host ----------------------------------------------------------------

// GuestID identifies one accepted TCP connection for its whole life.
type GuestID uint64

// MsgKind tells what a GuestMsg carries.
type MsgKind int

const (
	MsgJoin  MsgKind = iota // handshake done; answer with Welcome or Reject
	MsgLeave                // the guest left, was kicked or timed out; no more messages follow
	MsgLobby                // Lobby is set
	MsgInput                // Input is set: the guest's keys from now on
)

// GuestMsg is one thing a guest did, in arrival order per guest.
type GuestMsg struct {
	Guest GuestID
	Kind  MsgKind
	Lobby LobbyCmd
	Input sim.Input
}

// Announce is what the host advertises on the LAN once per second.
type Announce struct {
	HostChar string // the host's character id, shown as 「〈名字〉的房間」
	Humans   int
	Seats    int  // lobby head count
	Joinable bool // false while not in the lobby or when full
}

// HostConfig: zero values mean Port and the broadcast address 255.255.255.255.
type HostConfig struct {
	Addr      string // TCP listen address, e.g. ":42043" or "127.0.0.1:0"
	Broadcast string // UDP target for Announce, e.g. "255.255.255.255:42043"; "-" disables

	// Listener, when set, is used instead of listening on Addr, e.g. one
	// from ListenP2P. Close closes it.
	Listener net.Listener
}

// Host is the room owner's end.
type Host struct{ impl *host }

// Listen opens the room. The caller must Close it.
func Listen(cfg HostConfig) (*Host, error) { return listen(cfg) }

// Addr is the bound TCP address (useful with port 0).
func (h *Host) Addr() net.Addr { return h.impl.addr() }

// Poll returns everything guests did since the last call, oldest first.
func (h *Host) Poll() []GuestMsg { return h.impl.poll() }

// Welcome admits a joining guest as player p (from lobby.Join).
func (h *Host) Welcome(id GuestID, p lobby.PlayerNo) { h.impl.welcome(id, p) }

// Reject turns a joining guest away and closes its connection.
func (h *Host) Reject(id GuestID, r Reason) { h.impl.reject(id, r) }

// Kick drops a welcomed guest (no MsgLeave is reported for it).
func (h *Host) Kick(id GuestID) { h.impl.kick(id) }

// Broadcast queues u for every welcomed guest. A guest whose writer is
// still busy gets only the newest Screen/Lobby/State, but the Events of
// every skipped update are prepended to the next one it receives.
func (h *Host) Broadcast(u Update) { h.impl.broadcast(u) }

// SetAnnounce changes what the next discovery broadcast says.
func (h *Host) SetAnnounce(a Announce) { h.impl.setAnnounce(a) }

// Close tells every guest ReasonHostClosed, stops announcing and frees the port.
func (h *Host) Close() error { return h.impl.close() }

// ---- guest ---------------------------------------------------------------

// Guest is a joined player's end.
type Guest struct{ impl *guest }

// Dial connects, exchanges Hello and waits for Welcome. addr is "ip" or
// "ip:port" (Port when omitted). A refusal returns a RejectError.
func Dial(ctx context.Context, addr string) (*Guest, error) { return dial(ctx, addr) }

// Join is Dial over an already open connection, e.g. one from DialP2P. On
// failure c is closed.
func Join(ctx context.Context, c net.Conn) (*Guest, error) { return joinConn(ctx, c) }

// Player is the lobby number the host gave this guest.
func (g *Guest) Player() lobby.PlayerNo { return g.impl.player() }

// Updates returns every Update received since the last call, oldest first.
func (g *Guest) Updates() []Update { return g.impl.updates() }

// SendInput records the current keys; it is sent when it changes and at
// least every Heartbeat.
func (g *Guest) SendInput(in sim.Input) { g.impl.sendInput(in) }

// SendLobby queues a lobby command.
func (g *Guest) SendLobby(c LobbyCmd) { g.impl.sendLobby(c) }

// Err is nil while connected, then a RejectError (ReasonHostClosed or
// ReasonHostLost) forever after.
func (g *Guest) Err() error { return g.impl.err() }

// Close leaves the room (the host sees MsgLeave).
func (g *Guest) Close() error { return g.impl.close() }

// ---- discovery -----------------------------------------------------------

// Room is one advertised room.
type Room struct {
	Addr string // "ip:port" to pass to Dial
	Announce
	Seen time.Time
}

// Browser listens for Announce broadcasts until its context ends.
type Browser struct{ impl *browser }

// Browse starts listening on UDP addr (":42043" when empty).
func Browse(ctx context.Context, addr string) (*Browser, error) { return browse(ctx, addr) }

// Rooms lists rooms heard from in the last Timeout, sorted by Addr.
func (b *Browser) Rooms() []Room { return b.impl.rooms() }

// LocalIPv4 is the address to show on the host's lobby, e.g. "192.168.1.23".
func LocalIPv4() (string, error) { return localIPv4() }
