// Package node is this program's place on the network [spec P5]: a lasting
// identity, a libp2p host, finding nearby rooms by mDNS, invites to paste
// when mDNS does not reach, and a block list. Rooms (framework/session) and
// matches (framework/turn, framework/realtime) run their links over it.
//
// A link's other end is authenticated by libp2p: PeerOf tells who it is, so
// nobody on the LAN can take another player's seat by naming them.
package node

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/control"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/peerstore"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
	"github.com/libp2p/go-libp2p/p2p/net/swarm"
	ma "github.com/multiformats/go-multiaddr"
	msmux "github.com/multiformats/go-multistream"

	"github.com/kaobei-alabo/you-be-the-ball/framework/play"
)

// KeyFile is where a profile keeps its identity.
const KeyFile = "identity.key"

// Node is this program's libp2p host.
type Node struct {
	h    host.Host
	gate *gate

	mu        sync.Mutex
	announced map[string]io.Closer // mDNS services, kept until Close
}

// Open starts a node with the identity kept in dir (made on first use) and
// listening on listen, a multiaddr such as "/ip4/0.0.0.0/tcp/0".
func Open(dir, listen string) (*Node, error) {
	key, err := identity(dir)
	if err != nil {
		return nil, fmt.Errorf("node: identity: %w", err)
	}
	g := &gate{blocked: make(map[peer.ID]bool)}
	h, err := libp2p.New(libp2p.Identity(key), libp2p.ListenAddrStrings(listen), libp2p.DisableRelay(), libp2p.ConnectionGater(g))
	if err != nil {
		return nil, fmt.Errorf("node: start: %w", err)
	}
	return &Node{h: h, gate: g, announced: map[string]io.Closer{}}, nil
}

// Host is the libp2p host, for the framework's own protocols (Raft in
// framework/consensus/lan). Games never need it.
func (n *Node) Host() host.Host { return n.h }

// ID is this node's lasting identity.
func (n *Node) ID() string { return n.h.ID().String() }

// Close stops the node and every link over it.
func (n *Node) Close() error {
	n.mu.Lock()
	for svc, srv := range n.announced {
		// Not waited for: its goodbye can block for good (see mdnsStop),
		// and the host closing below ends what it announced anyway.
		go srv.Close()
		delete(n.announced, svc)
	}
	n.mu.Unlock()
	return n.h.Close()
}

// AddrInfo is where others reach this node: its local interfaces, not
// addresses chosen for public advertisement.
func (n *Node) AddrInfo() (peer.AddrInfo, error) {
	addrs, err := n.h.Network().InterfaceListenAddresses()
	if err == nil && len(addrs) == 0 {
		err = errors.New("node: no listening addresses")
	}
	return peer.AddrInfo{ID: n.h.ID(), Addrs: addrs}, err
}

// Learn remembers where a peer is, so Dial can reach it by ID alone; a room
// tells its members where the others are, for when the host changes.
func (n *Node) Learn(p peer.AddrInfo) {
	n.h.Peerstore().AddAddrs(p.ID, p.Addrs, peerstore.PermanentAddrTTL)
}

// Listen accepts links of protocol proto. Closing the listener stops
// accepting; the node stays open.
func (n *Node) Listen(proto string) net.Listener {
	return play.ListenP2P(n.h, protocol.ID(proto))
}

// ErrNotServed: the peer was reached, but does not serve the protocol (now).
// Its connection is fine, and so are its other protocols.
var ErrNotServed = errors.New("node: protocol not served")

// Dial opens a link of protocol proto to the peer with ID to, at the
// addresses learnt for it. If the peer answers that it does not serve
// proto, the error is ErrNotServed (errors.Is).
func (n *Node) Dial(ctx context.Context, to string, proto string) (net.Conn, error) {
	id, err := peer.Decode(to)
	if err != nil {
		return nil, fmt.Errorf("node: peer %q: %w", to, err)
	}
	n.forget(id) // a peer back online is reachable at once, not after libp2p's backoff
	c, err := n.dial(ctx, id, proto)
	if err != nil && ctx.Err() == nil && !errors.Is(err, msmux.ErrNotSupported[protocol.ID]{}) {
		// The connection libp2p kept may be one the other end has already
		// dropped (it restarted, or let us back in after a block): start
		// afresh. Not when the other end answered that it does not serve
		// proto: the connection then works, and every other protocol with
		// this peer (a room, a match) runs over it.
		_ = n.h.Network().ClosePeer(id)
		n.forget(id)
		c, err = n.dial(ctx, id, proto)
	}
	if errors.Is(err, msmux.ErrNotSupported[protocol.ID]{}) {
		return nil, fmt.Errorf("%w: %s on %s", ErrNotServed, proto, to)
	}
	return c, err
}

func (n *Node) dial(ctx context.Context, id peer.ID, proto string) (net.Conn, error) {
	return play.DialP2P(ctx, n.h, peer.AddrInfo{ID: id, Addrs: n.h.Peerstore().Addrs(id)}, protocol.ID(proto))
}

// PeerOf is the authenticated identity at the other end of a link made by
// Listen or Dial, or "" for any other connection (such as plain TCP in tests
// and a match played alone), whose other end is whoever it says it is.
func PeerOf(c net.Conn) string { return play.PeerOf(c) }

// Block refuses and drops every link with p while on: a kicked player's
// node cannot even connect.
func (n *Node) Block(p string, on bool) {
	id, err := peer.Decode(p)
	if err != nil {
		return // no node has this identity, so there is nothing to block
	}
	n.gate.mu.Lock()
	if on {
		n.gate.blocked[id] = true
	} else {
		delete(n.gate.blocked, id)
	}
	n.gate.mu.Unlock()
	n.reset(id)
}

// SetOffline refuses and drops every link while on, as if the network
// cable were pulled, without stopping the program (tests).
func (n *Node) SetOffline(on bool) {
	n.gate.mu.Lock()
	n.gate.offline = on
	n.gate.mu.Unlock()
	n.reset(n.h.Network().Peers()...)
}

// reset drops links and forgets failed dials, so a healed link is used at once.
func (n *Node) reset(peers ...peer.ID) {
	for _, p := range peers {
		_ = n.h.Network().ClosePeer(p)
	}
	n.forget(n.h.Peerstore().Peers()...)
}

// forget clears libp2p's dial backoff (5 s or more), which would otherwise
// keep a peer that is back online unreachable for that long.
func (n *Node) forget(peers ...peer.ID) {
	if s, ok := n.h.Network().(*swarm.Swarm); ok {
		for _, p := range peers {
			s.Backoff().Clear(p)
		}
	}
}

// Announce makes this node findable by Discover on service until Close;
// announcing it again does nothing. It announces the node only: what it
// offers is asked for over a protocol, and it may offer nothing for now.
// It is kept, not stopped per room, because stopping it can take seconds.
func (n *Node) Announce(service string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.announced[service] != nil {
		return nil
	}
	srv := mdns.NewMdnsService(n.h, service, found(func(peer.AddrInfo) {}))
	if err := srv.Start(); err != nil {
		stopMDNS(srv)
		return fmt.Errorf("node: announce: %w", err)
	}
	n.announced[service] = srv
	return nil
}

// mdnsStop is how long stopping mDNS may take. The mDNS library says
// goodbye with a multicast write that can block for good (seen on macOS
// with many interfaces); past this, it is left to finish on its own, so a
// room or the program is never stuck closing.
const mdnsStop = 2 * time.Second

func stopMDNS(srv io.Closer) {
	done := make(chan struct{})
	go func() {
		_ = srv.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(mdnsStop):
		log.Printf("node: mDNS is still stopping after %v; carrying on", mdnsStop)
	}
}

// Discover calls f, from its own goroutine, for each other node announcing
// service, until ctx ends. A node may be reported more than once.
func (n *Node) Discover(ctx context.Context, service string, f func(peer.AddrInfo)) error {
	peers := make(chan peer.AddrInfo, 32)
	srv := mdns.NewMdnsService(n.h, service, found(func(p peer.AddrInfo) {
		if p.ID == n.h.ID() {
			return
		}
		select {
		case peers <- p:
		default: // a burst of answers: the next round of mDNS repeats them
		}
	}))
	if err := srv.Start(); err != nil {
		stopMDNS(srv)
		return fmt.Errorf("node: discover: %w", err)
	}
	defer stopMDNS(srv)
	for {
		select {
		case <-ctx.Done():
			return nil
		case p := <-peers:
			n.Learn(p)
			f(p)
		}
	}
}

type found func(peer.AddrInfo)

func (f found) HandlePeerFound(p peer.AddrInfo) { f(p) }

// identity reads dir's key, or makes one and keeps it. A new key is written
// to a temporary file and linked into place, so two programs starting at
// once on one profile cannot end up with different identities.
func identity(dir string) (crypto.PrivKey, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, KeyFile)
	raw, err := os.ReadFile(path)
	if err == nil {
		return crypto.UnmarshalPrivateKey(raw)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key, _, err := crypto.GenerateEd25519Key(rand.Reader)
	if err != nil {
		return nil, err
	}
	raw, err = crypto.MarshalPrivateKey(key)
	if err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(dir, ".key-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(raw)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if err = os.Link(tmp.Name(), path); errors.Is(err, os.ErrExist) {
		return identity(dir) // another program made it first: use theirs
	} else if err != nil {
		return nil, err
	}
	return key, nil
}

type gate struct {
	mu      sync.Mutex
	offline bool
	blocked map[peer.ID]bool
}

func (g *gate) allow(p peer.ID) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return !g.offline && !g.blocked[p]
}

func (g *gate) InterceptPeerDial(p peer.ID) bool                 { return g.allow(p) }
func (g *gate) InterceptAddrDial(p peer.ID, _ ma.Multiaddr) bool { return g.allow(p) }
func (g *gate) InterceptAccept(network.ConnMultiaddrs) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return !g.offline
}
func (g *gate) InterceptSecured(_ network.Direction, p peer.ID, _ network.ConnMultiaddrs) bool {
	return g.allow(p)
}
func (g *gate) InterceptUpgraded(network.Conn) (bool, control.DisconnectReason) { return true, 0 }

// Protocol is one protocol of a node, as framework/turn's Links: rooms and
// matches each run on their own.
type Protocol struct {
	n  *Node
	id string
}

// Protocol is proto on this node.
func (n *Node) Protocol(proto string) Protocol { return Protocol{n: n, id: proto} }

// Listen accepts links of this protocol.
func (p Protocol) Listen() net.Listener { return p.n.Listen(p.id) }

// Dial opens a link of this protocol to peer.
func (p Protocol) Dial(ctx context.Context, peer string) (net.Conn, error) {
	return p.n.Dial(ctx, peer, p.id)
}
