// Package lan plays a room over libp2p: the lobby protocol before the start,
// Raft replication of every player's copy after it, and the API a front end uses.
package lan

import (
	"context"
	"errors"
	"io"
	"sync"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/net/swarm"
	ma "github.com/multiformats/go-multiaddr"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
)

// A new name, so builds that speak the old protocol do not list new rooms.
const service = "_ybtb-v2._udp"

// Invite is framework/node's: the room, its host and its secret.
type Invite = node.Invite

// Parse reads an invite pasted as text.
func Parse(text string) (Invite, error) { return node.ParseInvite(text) }

// wrapHost lets tests put a simulated network between players (delay_test.go).
var wrapHost func(host.Host) host.Host

// Node is this program's libp2p host. It serves the lobby protocol for every
// Player made from it.
type Node struct {
	nd    *node.Node
	h     host.Host // unexported: front ends must not replace the protocol handlers
	mu    sync.Mutex
	rooms map[string]*Player
}

func New(dir, listen string) (*Node, error) {
	nd, err := node.Open(dir, listen)
	if err != nil {
		return nil, err
	}
	h := nd.Host()
	if wrapHost != nil {
		h = wrapHost(h)
	}
	n := &Node{nd: nd, h: h, rooms: make(map[string]*Player)}
	h.SetStreamHandler(lobbyProto, n.serve)
	h.SetStreamHandler(oldProto, upgrade)
	return n, nil
}

func (n *Node) ID() peer.ID  { return n.h.ID() }
func (n *Node) Close() error { return n.h.Close() }

// SetOffline refuses and closes every connection while on, as if the network
// cable were pulled, without stopping the program.
func (n *Node) SetOffline(on bool) { n.nd.SetOffline(on) }

// block cuts this node off from one peer (tests).
func (n *Node) block(p peer.ID, on bool) { n.nd.Block(p.String(), on) }

// forget clears libp2p's dial backoff (5 s or more), which would otherwise keep
// a peer that is back online unreachable for that long.
func (n *Node) forget(peers ...peer.ID) {
	if s, ok := n.h.Network().(*swarm.Swarm); ok {
		for _, p := range peers {
			s.Backoff().Clear(p)
		}
	}
}

func (n *Node) addrs() ([]ma.Multiaddr, error) {
	// Local interfaces, not addresses chosen for public advertisement.
	addrs, err := n.h.Network().InterfaceListenAddresses()
	if err == nil && len(addrs) == 0 {
		err = errors.New("no listening addresses")
	}
	return addrs, err
}

func (n *Node) add(p *Player) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.rooms[p.id] != nil {
		return errors.New("already in this room")
	}
	n.rooms[p.id] = p
	return nil
}

func (n *Node) remove(p *Player) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.rooms[p.id] == p {
		delete(n.rooms, p.id)
	}
}

func (n *Node) room(id string) *Player {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.rooms[id]
}

func (n *Node) listing() (room.LobbyInfo, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, p := range n.rooms {
		if p.lobby != nil {
			if info, err := p.lobby.Listing(); err == nil {
				return info, nil
			}
		}
	}
	return room.LobbyInfo{}, errors.New("no open public room")
}

// Advertise announces the peer, not its room, roster, or invite secret. It
// lasts until the node closes; closing what it returns does nothing.
func Advertise(n *Node) (io.Closer, error) { return nopCloser{}, n.nd.Announce(service) }

type nopCloser struct{}

func (nopCloser) Close() error { return nil }

// Browse asks nearby nodes for a public lobby with a free seat. It takes no seat.
func Browse(ctx context.Context, n *Node, found func(Invite, room.LobbyInfo)) error {
	peers := make(chan peer.AddrInfo, 32)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errc := make(chan error, 1)
	go func() {
		errc <- n.nd.Discover(ctx, service, func(p peer.AddrInfo) {
			select {
			case peers <- p:
			default:
			}
		})
	}()
	seen := make(map[peer.ID]bool)
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errc:
			return err
		case p := <-peers:
			if seen[p.ID] {
				continue
			}
			info, err := list(ctx, n, p)
			if err != nil || info.Host != p.ID.String() {
				continue
			}
			seen[p.ID] = true
			found(Invite{Room: info.ID, Host: p}, info)
		}
	}
}

// list asks one node for its public lobby.
func list(ctx context.Context, n *Node, p peer.AddrInfo) (room.LobbyInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := n.h.Connect(ctx, p); err != nil {
		return room.LobbyInfo{}, err
	}
	r, err := ask(ctx, n, p.ID, request{Op: "list"})
	if err == nil && r.Err != "" {
		err = errors.New(r.Err)
	} else if err == nil && r.Lobby == nil {
		err = errors.New("missing listing")
	}
	if err != nil {
		return room.LobbyInfo{}, err
	}
	return *r.Lobby, nil
}
