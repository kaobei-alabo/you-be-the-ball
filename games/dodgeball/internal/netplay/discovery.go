package netplay

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sort"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	defaultBroadcast = "255.255.255.255"
	magic            = "ybtb"
	maxDatagram      = 1024 // larger datagrams are ignored
	maxCharLen       = 64   // bytes of Announce.HostChar
	maxSeats         = 64
)

// beacon is one discovery datagram, JSON encoded.
type beacon struct {
	Magic   string
	Version string
	TCPPort int
	Announce
}

func encodeBeacon(a Announce, port int) ([]byte, error) {
	b, err := json.Marshal(beacon{Magic: magic, Version: Version, TCPPort: port, Announce: a})
	if err != nil {
		return nil, fmt.Errorf("netplay: encode announce: %w", err)
	}
	return b, nil
}

// decodeBeacon parses and validates an untrusted datagram.
func decodeBeacon(p []byte) (beacon, bool) {
	var b beacon
	if len(p) > maxDatagram || json.Unmarshal(p, &b) != nil {
		return beacon{}, false
	}
	a := b.Announce
	ok := b.Magic == magic && b.Version == Version &&
		b.TCPPort > 0 && b.TCPPort <= 65535 &&
		a.Humans >= 0 && a.Seats >= 0 && a.Humans <= a.Seats && a.Seats <= maxSeats &&
		len(a.HostChar) <= maxCharLen && utf8.ValidString(a.HostChar)
	return b, ok
}

// ---- host side -------------------------------------------------------------

// startAnnouncer begins broadcasting unless target is "-".
func (h *Host) startAnnouncer(target string) error {
	if target == "-" || h.tcpPort == 0 {
		return nil
	}
	if target == "" {
		target = net.JoinHostPort(defaultBroadcast, strconv.Itoa(Port))
	}
	to, err := net.ResolveUDPAddr("udp4", target)
	if err != nil {
		return fmt.Errorf("netplay: broadcast address %q: %w", target, err)
	}
	pc, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		return fmt.Errorf("netplay: open broadcast socket: %w", err)
	}
	h.wg.Add(1)
	go h.announceLoop(pc, to)
	return nil
}

func (h *Host) announceLoop(pc net.PacketConn, to net.Addr) {
	defer h.wg.Done()
	defer pc.Close()
	port := h.tcpPort
	t := time.NewTicker(h.tune.announce)
	defer t.Stop()
	logged := false
	for {
		if err := h.sendBeacon(pc, to, port); err != nil && !logged {
			log.Printf("netplay: room announce failed (will keep trying): %v", err)
			logged = true
		}
		select {
		case <-h.done:
			return
		case <-t.C:
		}
	}
}

func (h *Host) sendBeacon(pc net.PacketConn, to net.Addr, port int) error {
	b, err := encodeBeacon(h.announce(), port)
	if err != nil {
		return err
	}
	if _, err := pc.WriteTo(b, to); err != nil {
		return fmt.Errorf("netplay: send announce to %s: %w", to, err)
	}
	return nil
}

// ---- browser ---------------------------------------------------------------

type browser struct {
	pc   net.PacketConn
	tune tuning
	done chan struct{} // closed when the read loop exits

	mu   sync.Mutex
	seen map[string]Room
}

func browse(ctx context.Context, addr string) (*Browser, error) {
	if addr == "" {
		addr = ":" + strconv.Itoa(Port)
	}
	pc, err := net.ListenPacket("udp4", addr)
	if err != nil {
		return nil, fmt.Errorf("netplay: browse %s: %w", addr, err)
	}
	b := &browser{pc: pc, tune: tune, done: make(chan struct{}), seen: map[string]Room{}}
	context.AfterFunc(ctx, func() { _ = pc.Close() })
	go b.readLoop(ctx)
	return &Browser{impl: b}, nil
}

func (b *browser) addr() net.Addr { return b.pc.LocalAddr() }

func (b *browser) readLoop(ctx context.Context) {
	defer close(b.done)
	buf := make([]byte, maxDatagram+1)
	for {
		n, from, err := b.pc.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			time.Sleep(10 * time.Millisecond) // transient (e.g. ICMP): keep listening
			continue
		}
		b.heard(buf[:n], from)
	}
}

func (b *browser) heard(p []byte, from net.Addr) {
	ua, ok := from.(*net.UDPAddr)
	if !ok {
		return
	}
	bc, ok := decodeBeacon(p)
	if !ok {
		return
	}
	addr := net.JoinHostPort(ua.IP.String(), strconv.Itoa(bc.TCPPort))
	b.mu.Lock()
	b.seen[addr] = Room{Addr: addr, Announce: bc.Announce, Seen: time.Now()}
	b.mu.Unlock()
}

func (b *browser) rooms() []Room {
	cutoff := time.Now().Add(-b.tune.timeout)
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Room, 0, len(b.seen))
	for k, r := range b.seen {
		if r.Seen.Before(cutoff) {
			delete(b.seen, k)
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Addr < out[j].Addr })
	return out
}
