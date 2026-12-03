package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"

	"github.com/kaobei-alabo/you-be-the-ball/framework/node"
)

// service is the mDNS name rooms are found by.
const service = "_ybtb-room._udp"

// listingProto is how a finder asks a node about its room. It carries no
// version: a room of another version is still listed, so a player sees
// why they cannot join it.
const listingProto = "/ybtb/listing/1"

// maxListing bounds an answer.
const maxListing = 64 << 10

// askFor bounds asking one node.
const askFor = 2 * time.Second

// Listing is a room as the room list shows it [spec Q13].
type Listing struct {
	Invite   node.Invite
	App      string // the app version it runs; another cannot join
	HostName string
	Game     string // the game chosen, or being played
	Playing  bool
	Members  int
	Cap      int
}

// Joinable is whether this app may join the room.
func (l Listing) Joinable(app string) bool { return l.App == app && l.Members < l.Cap }

func (r *Room) listing() (Listing, bool) {
	if r.Host() != r.Me() {
		return Listing{}, false // only the host answers, so a room is listed once
	}
	inv, err := r.Invite()
	if err != nil {
		return Listing{}, false
	}
	s := r.State()
	l := Listing{Invite: inv, App: r.cfg.App, Game: s.Game, Playing: s.Match != nil, Members: len(s.Members), Cap: len(r.cfg.Cast)}
	if m, ok := s.Member(r.Me()); ok {
		l.HostName = m.Name
	}
	return l, true
}

// serveListing answers finders and makes this node findable.
func (r *Room) serveListing() {
	h := r.cfg.Node.Host()
	h.SetStreamHandler(listingProto, func(s network.Stream) {
		defer s.Close()
		_ = s.SetDeadline(time.Now().Add(askFor))
		if l, ok := r.listing(); ok {
			_ = json.NewEncoder(s).Encode(l)
		}
	})
	if err := r.cfg.Node.Announce(service); err != nil {
		log.Printf("session: mDNS: %v; this room can still be joined by invite", err)
	}
}

// stopListing stops answering; the node stays findable, answering nothing.
func (r *Room) stopListing() { r.cfg.Node.Host().RemoveStreamHandler(listingProto) }

// Finding rooms keeps two questions apart [spec P6]: mDNS says who is on
// the LAN, once per node and then from its cache; what each one offers is
// asked over the listing protocol, again and again. A room opened after its
// node was first seen (it had browsed before, or hosted and left) would
// otherwise never be listed: its node announces no news.
const (
	askEvery  = 2 * time.Second  // how often every node seen is asked again
	forgetFor = 30 * time.Second // a node unreachable this long is dropped
)

// Browse calls found, from its own goroutines, with each room nearby every
// time its host answers (about every askEvery), until ctx ends. A caller
// drops a room it has not heard of lately: it closed, or its host left.
func Browse(ctx context.Context, n *node.Node, found func(Listing)) error {
	discover := func(ctx context.Context, f func(string)) error {
		return n.Discover(ctx, service, func(p peer.AddrInfo) { f(p.ID.String()) })
	}
	ask := func(ctx context.Context, p string) (Listing, error) { return Ask(ctx, n, p) }
	return browse(ctx, askEvery, forgetFor, discover, ask, found)
}

// browse is Browse with its timing and its two questions given, so tests
// need no network.
func browse(ctx context.Context, every, forget time.Duration, discover func(context.Context, func(string)) error,
	ask func(context.Context, string) (Listing, error), found func(Listing)) error {
	var mu sync.Mutex
	seen := map[string]time.Time{} // node → when it last answered, or was found
	asking := map[string]bool{}
	askOne := func(p string) {
		mu.Lock()
		if _, known := seen[p]; !known || asking[p] { // dropped since, or being asked
			mu.Unlock()
			return
		}
		asking[p] = true
		mu.Unlock()
		go func() {
			l, err := ask(ctx, p)
			mu.Lock()
			defer mu.Unlock()
			delete(asking, p)
			switch {
			case err == nil, errors.Is(err, node.ErrNotServed), errors.Is(err, errNoRoom):
				seen[p] = time.Now() // there, with a room or without one yet
			case time.Since(seen[p]) > forget:
				delete(seen, p) // gone
				return
			}
			if err == nil {
				found(l)
			}
		}()
	}
	errc := make(chan error, 1)
	go func() {
		errc <- discover(ctx, func(p string) {
			mu.Lock()
			if _, known := seen[p]; !known {
				seen[p] = time.Now()
			}
			mu.Unlock()
			askOne(p)
		})
	}()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errc:
			if err != nil {
				return err
			}
		case <-t.C:
			mu.Lock()
			peers := make([]string, 0, len(seen))
			for p := range seen {
				peers = append(peers, p)
			}
			mu.Unlock()
			for _, p := range peers {
				askOne(p)
			}
		}
	}
}

// errNoRoom: the node serves listings but hosts no room now.
var errNoRoom = errors.New("session: hosts no room")

// Ask asks the node peer about the room it hosts.
func Ask(ctx context.Context, n *node.Node, p string) (Listing, error) {
	ctx, cancel := context.WithTimeout(ctx, askFor)
	defer cancel()
	c, err := n.Dial(ctx, p, listingProto)
	if err != nil {
		return Listing{}, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(askFor))
	var l Listing
	if err := json.NewDecoder(io.LimitReader(c, maxListing)).Decode(&l); err != nil {
		return Listing{}, fmt.Errorf("%w: %s", errNoRoom, p)
	}
	if l.Invite.Host.ID.String() != p {
		return Listing{}, fmt.Errorf("session: %s answered for another host", p)
	}
	return l, nil
}

// addrInfo is where member m is.
func addrInfo(m Member) (peer.AddrInfo, error) {
	id, err := peer.Decode(m.Peer)
	if err != nil {
		return peer.AddrInfo{}, err
	}
	info := peer.AddrInfo{ID: id}
	for _, a := range m.Addrs {
		if addr, err := ma.NewMultiaddr(a); err == nil {
			info.Addrs = append(info.Addrs, addr)
		}
	}
	return info, nil
}
