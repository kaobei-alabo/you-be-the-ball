// Package netplay is the dodgeball's LAN play [spec 19]: guests send keys
// and lobby commands, the host runs the sim and sends every guest the latest
// state plus the events since its last update. The link itself is
// framework/play, with the dodgeball's types (LobbyCmd, sim.Input, Update);
// this package adds the dodgeball's reasons, update merging and validation,
// and finding rooms by UDP broadcast.
//
// Every method here is safe to call from the ebiten Update goroutine and
// never blocks on the network.
package netplay

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	p2phost "github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"

	"github.com/kaobei-alabo/you-be-the-ball/framework/play"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Port is the default TCP (play) and UDP (discovery) port [spec 19.3].
const Port = 42043

// Version must match on both ends; bump it whenever the wire format changes.
const Version = "ybtb-lan-2" // 2: one input per frame, numbered [spec D15]

// Timeout: either side treats a connection silent this long as dropped.
const Timeout = 3 * time.Second

// Heartbeat: a guest that sent nothing this long resends its last input; the
// host's updates (sent every tick) keep the other direction alive.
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
	ReasonHostLost          // the host went silent (Timeout) or the link broke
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

// toPlay and fromPlay map reasons to and from framework/play: the link's own
// reasons map directly, the dodgeball's go above play.ReasonGame.
func toPlay(r Reason) play.Reason {
	switch r {
	case ReasonVersion:
		return play.ReasonVersion
	case ReasonHostClosed:
		return play.ReasonHostClosed
	case ReasonHostLost:
		return play.ReasonHostLost
	}
	return play.ReasonGame + play.Reason(r)
}

func fromPlay(r play.Reason) Reason {
	switch r {
	case play.ReasonVersion:
		return ReasonVersion
	case play.ReasonHostClosed:
		return ReasonHostClosed
	case play.ReasonHostLost:
		return ReasonHostLost
	}
	return validRejectReason(Reason(r - play.ReasonGame))
}

// rejectOf turns a framework/play error into this package's RejectError.
func rejectOf(err error) error {
	var re play.RejectError
	if errors.As(err, &re) {
		return RejectError{Reason: fromPlay(re.Reason)}
	}
	return err
}

func config() play.Config[Update] {
	return play.Config[Update]{
		Version:   Version,
		Timeout:   tune.timeout,
		Heartbeat: tune.heartbeat,
		Merge:     func(older, newer Update) Update { return *mergeUpdate(&older, newer) },
		Valid:     func(u Update) bool { return validUpdate(&u) },
	}
}

// ---- host ----------------------------------------------------------------

// GuestID identifies one accepted connection for its whole life.
type GuestID = play.GuestID

// MsgKind tells what a GuestMsg carries.
type MsgKind int

const (
	MsgJoin  MsgKind = iota // handshake done; answer with Welcome or Reject
	MsgLeave                // the guest left, was kicked or timed out; no more messages follow
	MsgLobby                // Lobby is set
)

// GuestMsg is one thing a guest did, in arrival order per guest. Keys are
// not messages: take them once per tick with Host.Inputs.
type GuestMsg struct {
	Guest GuestID
	Kind  MsgKind
	Lobby LobbyCmd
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
	// from ListenP2P. Rooms are only announced on TCP. Close closes it.
	Listener net.Listener
}

// Host is the room owner's end.
type Host struct {
	p       *play.Host[LobbyCmd, sim.Input, Update]
	tcpPort int // announced; 0 when not on TCP
	tune    tuning
	wg      sync.WaitGroup
	done    chan struct{} // closed by Close; stops the announcer

	mu  sync.Mutex
	ann Announce
}

// Listen opens the room. The caller must Close it.
func Listen(cfg HostConfig) (*Host, error) {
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
	h := &Host{tune: tune, done: make(chan struct{})}
	if a, ok := ln.Addr().(*net.TCPAddr); ok {
		h.tcpPort = a.Port
	}
	h.p = play.Listen[LobbyCmd, sim.Input, Update](ln, config())
	if err := h.startAnnouncer(cfg.Broadcast); err != nil {
		_ = h.p.Close()
		return nil, err
	}
	return h, nil
}

// Addr is the bound address (useful with port 0).
func (h *Host) Addr() net.Addr { return h.p.Addr() }

// Poll returns the joins, leaves and lobby commands since the last call,
// oldest first. Invalid lobby commands are dropped.
func (h *Host) Poll() []GuestMsg {
	var out []GuestMsg
	for _, m := range h.p.Poll() {
		switch m.Kind {
		case play.MsgJoin:
			out = append(out, GuestMsg{Guest: m.Guest, Kind: MsgJoin})
		case play.MsgLeave:
			out = append(out, GuestMsg{Guest: m.Guest, Kind: MsgLeave})
		case play.MsgCmd:
			if validLobbyCmd(m.Cmd) {
				out = append(out, GuestMsg{Guest: m.Guest, Kind: MsgLobby, Lobby: m.Cmd})
			}
		}
	}
	return out
}

// Inputs returns every welcomed guest's keys for this tick, in the order the
// guest pressed them [spec D15]. Call it once per tick.
func (h *Host) Inputs() map[GuestID]sim.Input { return h.p.Inputs() }

// Welcome admits a joining guest as player p (from lobby.Join).
func (h *Host) Welcome(id GuestID, p lobby.PlayerNo) { h.p.Welcome(id, int(p)) }

// Reject turns a joining guest away and closes its connection.
func (h *Host) Reject(id GuestID, r Reason) { h.p.Reject(id, toPlay(r)) }

// Kick drops a welcomed guest (no MsgLeave is reported for it).
func (h *Host) Kick(id GuestID) { h.p.Kick(id) }

// Broadcast queues u for every welcomed guest. A guest whose writer is
// still busy gets only the newest Screen/Lobby/State, but the Events of
// every skipped update are prepended to the next one it receives.
func (h *Host) Broadcast(u Update) { h.p.Broadcast(*mergeUpdate(nil, u)) } // a copy: the caller keeps u

// SetAnnounce changes what the next discovery broadcast says.
func (h *Host) SetAnnounce(a Announce) {
	h.mu.Lock()
	h.ann = a
	h.mu.Unlock()
}

func (h *Host) announce() Announce {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.ann
}

// Close tells every guest ReasonHostClosed, stops announcing and frees the port.
func (h *Host) Close() error {
	select {
	case <-h.done:
		return nil
	default:
	}
	close(h.done)
	h.wg.Wait()
	return h.p.Close()
}

// ---- guest ---------------------------------------------------------------

// Guest is a joined player's end.
type Guest struct {
	g *play.Guest[LobbyCmd, sim.Input, Update]
}

// dialAddr adds the default Port when addr has none.
func dialAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	}
	return net.JoinHostPort(strings.Trim(addr, "[]"), strconv.Itoa(Port))
}

// Dial connects, exchanges Hello and waits for Welcome. addr is "ip" or
// "ip:port" (Port when omitted). A refusal returns a RejectError.
func Dial(ctx context.Context, addr string) (*Guest, error) {
	ctx, cancel := context.WithTimeout(ctx, tune.timeout)
	defer cancel()
	target := dialAddr(addr)
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", target)
	if err != nil {
		return nil, fmt.Errorf("netplay: dial %s: %w", target, err)
	}
	return Join(ctx, c)
}

// Join is Dial over an already open connection, e.g. one from DialP2P. On
// failure c is closed.
func Join(ctx context.Context, c net.Conn) (*Guest, error) {
	g, err := play.Join[LobbyCmd, sim.Input, Update](ctx, c, config())
	if err != nil {
		return nil, rejectOf(err)
	}
	if lobby.PlayerNo(g.Player()) <= lobby.Host {
		_ = g.Close()
		return nil, fmt.Errorf("netplay: host gave invalid player %d", g.Player())
	}
	return &Guest{g: g}, nil
}

// Player is the lobby number the host gave this guest.
func (g *Guest) Player() lobby.PlayerNo { return lobby.PlayerNo(g.g.Player()) }

// Updates returns every Update received since the last call, oldest first.
func (g *Guest) Updates() []Update {
	fs := g.g.Updates()
	if len(fs) == 0 {
		return nil
	}
	out := make([]Update, len(fs))
	for i, f := range fs {
		out[i] = f.Update
		out[i].Seq = f.Seq
	}
	return out
}

// SendInput sends this tick's keys. Call it once per tick, also when nothing
// changed: the host takes the keys in order, one tick's worth per tick.
func (g *Guest) SendInput(in sim.Input) { g.g.Input(in) }

// SendLobby queues a lobby command.
func (g *Guest) SendLobby(c LobbyCmd) { g.g.Send(c) }

// Err is nil while connected, then a RejectError (ReasonHostClosed or
// ReasonHostLost) forever after.
func (g *Guest) Err() error { return rejectOf(g.g.Err()) }

// Close leaves the room (the host sees MsgLeave).
func (g *Guest) Close() error { return g.g.Close() }

// ---- libp2p ----------------------------------------------------------------

// P2PProtocol is the libp2p protocol a room is served on [spec P1].
const P2PProtocol = protocol.ID("/you-be-the-ball/netplay/" + Version)

// ListenP2P serves rooms on h; pass it as HostConfig.Listener.
func ListenP2P(h p2phost.Host) net.Listener { return play.ListenP2P(h, P2PProtocol) }

// DialP2P opens a connection to the room served by peer to; pass it to Join.
func DialP2P(ctx context.Context, h p2phost.Host, to peer.AddrInfo) (net.Conn, error) {
	return play.DialP2P(ctx, h, to, P2PProtocol)
}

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
