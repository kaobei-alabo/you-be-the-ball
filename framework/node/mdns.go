package node

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/zeroconf/v2"
	ma "github.com/multiformats/go-multiaddr"
)

// mDNS runs on each network interface apart [spec D6].
//
// zeroconf, given several interfaces, answers on all of them through one
// socket, writing to each in turn. On macOS a write to some interfaces (a
// virtual machine's bridge, seen with OrbStack and Docker) can block for
// good, and every later answer then waits behind it: the node announces
// nothing ever again, so nobody finds its room. With a responder and a
// browser per interface, each with its own sockets, a stuck interface
// silences only itself. Reproduced: a dozen programs announcing at once on
// one Mac missed each other about one time in three; per interface, never.
//
// What is announced is libp2p's mDNS format: the node's addresses as
// "dnsaddr=" TXT records.

const (
	mdnsDomain    = "local"
	dnsaddrPrefix = "dnsaddr="
	// mdnsPort is required by mDNS but unused: the addresses carry ports.
	mdnsPort = 4001
	// mdnsStop is how long stopping a responder may take. Its goodbye is a
	// multicast write that can block for good on a stuck interface; past
	// this it is left to finish on its own, so the program is never stuck
	// closing.
	mdnsStop = 2 * time.Second
)

// What mDNS runs on, apart for tests.
var (
	mdnsInterfaces = multicastInterfaces
	respondOn      = zeroconfRespond
	browseOn       = zeroconfBrowse
)

// responder answers for this node on one interface.
type responder interface{ Shutdown() }

func zeroconfRespond(iface net.Interface, instance, service string, ips, txt []string) (responder, error) {
	return zeroconf.RegisterProxy(instance, service, mdnsDomain, mdnsPort, instance, ips, txt, []net.Interface{iface})
}

func zeroconfBrowse(ctx context.Context, iface net.Interface, service string, entries chan<- *zeroconf.ServiceEntry) error {
	return zeroconf.Browse(ctx, service, mdnsDomain, entries, zeroconf.SelectIfaces([]net.Interface{iface}))
}

// multicastInterfaces are the interfaces mDNS may run on: up, able to
// multicast and with an address, loopback included (two programs on one
// computer). One without an address (a bridge's members) could not take
// part, and zeroconf would only log that.
func multicastInterfaces() []net.Interface {
	all, err := net.Interfaces()
	if err != nil {
		log.Printf("node: mDNS: list interfaces: %v", err)
		return nil
	}
	var out []net.Interface
	for _, i := range all {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagMulticast == 0 {
			continue
		}
		if addrs, err := i.Addrs(); err == nil && len(addrs) > 0 {
			out = append(out, i)
		}
	}
	return out
}

// announcement is a node announced on every interface that would take it.
type announcement struct{ rs []responder }

// Close stops every responder at once, waiting mdnsStop at most.
func (a *announcement) Close() error {
	var wg sync.WaitGroup
	for _, r := range a.rs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.Shutdown()
		}()
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(mdnsStop):
		log.Printf("node: mDNS is still stopping after %v; carrying on", mdnsStop)
	}
	return nil
}

// announce starts a responder on each interface for this node.
func (n *Node) announce(service string) (*announcement, error) {
	info, err := n.AddrInfo()
	if err != nil {
		return nil, err
	}
	addrs, err := peer.AddrInfoToP2pAddrs(&info)
	if err != nil {
		return nil, err
	}
	var txt []string
	for _, a := range addrs {
		if suitable(a) {
			txt = append(txt, dnsaddrPrefix+a.String())
		}
	}
	ips := firstIPs(info.Addrs)
	if len(txt) == 0 || len(ips) == 0 {
		return nil, errors.New("no address to announce")
	}
	instance := randomName()
	a := &announcement{}
	var errs []error
	for _, iface := range mdnsInterfaces() {
		r, err := respondOn(iface, instance, service, ips, txt)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", iface.Name, err)) // an interface that cannot multicast
			continue
		}
		a.rs = append(a.rs, r)
	}
	if len(a.rs) == 0 {
		return nil, fmt.Errorf("no interface would announce: %w", errors.Join(errs...))
	}
	return a, nil
}

// discover browses every interface until ctx ends, calling f for each node
// found (this one aside), from one goroutine.
func (n *Node) discover(ctx context.Context, service string, f func(peer.AddrInfo)) error {
	ifaces, browse := mdnsInterfaces(), browseOn
	if len(ifaces) == 0 {
		return errors.New("no interface to browse")
	}
	entries := make(chan *zeroconf.ServiceEntry, 64)
	failed := make(chan error, len(ifaces))
	for _, iface := range ifaces {
		ch := make(chan *zeroconf.ServiceEntry, 32)
		go func() {
			// A browse stuck on its interface (its query write blocked)
			// never returns; it holds nothing the others need.
			if err := browse(ctx, iface, service, ch); err != nil {
				failed <- fmt.Errorf("%s: %w", iface.Name, err)
			}
		}()
		go func() {
			// Drain until zeroconf closes ch, so it never blocks on us;
			// pass entries on while anyone is listening.
			for e := range ch {
				select {
				case entries <- e:
				case <-ctx.Done():
				}
			}
		}()
	}
	var errs []error
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-failed:
			if errs = append(errs, err); len(errs) == len(ifaces) {
				return fmt.Errorf("no interface would browse: %w", errors.Join(errs...))
			}
		case e := <-entries:
			for _, p := range peersOf(e) {
				if p.ID != n.h.ID() {
					n.Learn(p)
					f(p)
				}
			}
		}
	}
}

// peersOf reads the nodes an entry announces from its dnsaddr TXT records.
func peersOf(e *zeroconf.ServiceEntry) []peer.AddrInfo {
	var addrs []ma.Multiaddr
	for _, t := range e.Text {
		s, ok := strings.CutPrefix(t, dnsaddrPrefix)
		if !ok {
			continue
		}
		if a, err := ma.NewMultiaddr(s); err == nil {
			addrs = append(addrs, a)
		}
	}
	infos, err := peer.AddrInfosFromP2pAddrs(addrs...)
	if err != nil {
		return nil
	}
	return infos
}

// suitable is whether a is worth announcing on the LAN: a plain IP address,
// not a relay or a browser transport (libp2p's rule).
func suitable(a ma.Multiaddr) bool {
	first, _ := ma.SplitFirst(a)
	if first == nil || first.Protocol().Code != ma.P_IP4 && first.Protocol().Code != ma.P_IP6 {
		return false
	}
	ok := true
	ma.ForEach(a, func(c ma.Component) bool {
		switch c.Protocol().Code {
		case ma.P_CIRCUIT, ma.P_WEBTRANSPORT, ma.P_WEBRTC, ma.P_WEBRTC_DIRECT, ma.P_WS, ma.P_WSS:
			ok = false
		}
		return ok
	})
	return ok
}

// firstIPs are the first IPv4 and IPv6 address in addrs, as mDNS's A and
// AAAA records (libp2p's rule; the TXT records are what is read).
func firstIPs(addrs []ma.Multiaddr) []string {
	var ip4, ip6 string
	for _, a := range addrs {
		first, _ := ma.SplitFirst(a)
		switch {
		case first == nil:
		case ip4 == "" && first.Protocol().Code == ma.P_IP4:
			ip4 = first.Value()
		case ip6 == "" && first.Protocol().Code == ma.P_IP6:
			ip6 = first.Value()
		}
	}
	var out []string
	for _, ip := range []string{ip4, ip6} {
		if ip != "" {
			out = append(out, ip)
		}
	}
	return out
}

// randomName is an mDNS instance name nobody else has.
func randomName() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand.Read does not fail
	return fmt.Sprintf("ybtb-%x", b)
}
