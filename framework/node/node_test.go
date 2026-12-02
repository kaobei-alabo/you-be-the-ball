package node

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
)

const loopback = "/ip4/127.0.0.1/tcp/0"

func open(t *testing.T, dir string) *Node {
	t.Helper()
	n, err := Open(dir, loopback)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { n.Close() })
	return n
}

// pair opens two nodes that know where each other are.
func pair(t *testing.T) (a, b *Node) {
	t.Helper()
	a, b = open(t, t.TempDir()), open(t, t.TempDir())
	for _, n := range []*Node{a, b} {
		info, err := n.AddrInfo()
		if err != nil {
			t.Fatal(err)
		}
		a.Learn(info)
		b.Learn(info)
	}
	return a, b
}

func TestAProfileKeepsItsIdentity(t *testing.T) {
	dir := t.TempDir()
	first := open(t, dir)
	id := first.ID()
	first.Close()
	if again := open(t, dir); again.ID() != id {
		t.Errorf("reopened as %s, want %s", again.ID(), id)
	}
	if other := open(t, t.TempDir()); other.ID() == id {
		t.Error("another profile has the same identity")
	}
}

func TestTwoProgramsOnOneProfileAgreeOnItsIdentity(t *testing.T) {
	dir := t.TempDir()
	ids := make([]string, 4)
	var wg sync.WaitGroup
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			k, err := identity(dir)
			if err != nil {
				t.Error(err)
				return
			}
			raw, _ := k.GetPublic().Raw()
			ids[i] = string(raw)
		}()
	}
	wg.Wait()
	for _, id := range ids[1:] {
		if id != ids[0] {
			t.Fatal("two identities for one profile")
		}
	}
}

func TestALinkKnowsWhoIsAtTheOtherEnd(t *testing.T) {
	a, b := pair(t)
	ln := a.Listen("/test/1")
	defer ln.Close()
	accepted := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			accepted <- c
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := b.Dial(ctx, a.ID(), "/test/1")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Write([]byte("hi")); err != nil {
		t.Fatal(err)
	}
	s := <-accepted
	defer s.Close()
	buf := make([]byte, 2)
	if _, err := io.ReadFull(s, buf); err != nil || string(buf) != "hi" {
		t.Fatalf("read %q, %v", buf, err)
	}
	if got := PeerOf(s); got != b.ID() {
		t.Errorf("host sees %q, want %q", got, b.ID())
	}
	if got := PeerOf(c); got != a.ID() {
		t.Errorf("guest sees %q, want %q", got, a.ID())
	}
	plain, _ := net.Pipe()
	if PeerOf(plain) != "" {
		t.Error("a plain connection has no authenticated peer")
	}
}

func TestABlockedPeerCannotConnect(t *testing.T) {
	a, b := pair(t)
	ln := a.Listen("/test/1")
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	a.Block(b.ID(), true)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if c, err := b.Dial(ctx, a.ID(), "/test/1"); err == nil {
		c.Close()
		t.Fatal("a blocked peer connected")
	}
	a.Block(b.ID(), false)
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := b.Dial(ctx, a.ID(), "/test/1")
	if err != nil {
		t.Fatalf("unblocked, but: %v", err)
	}
	c.Close()
}

func TestAnInviteReadsBack(t *testing.T) {
	a := open(t, t.TempDir())
	info, err := a.AddrInfo()
	if err != nil {
		t.Fatal(err)
	}
	text, err := Invite{Room: "r1", Host: info, Secret: "s"}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseInvite(text)
	if err != nil || got.Room != "r1" || got.Host.ID != info.ID || got.Secret != "s" || len(got.Host.Addrs) != len(info.Addrs) {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, bad := range []string{"", "not base64!", text[:len(text)/2], string(make([]byte, maxInvite+1))} {
		if _, err := ParseInvite(bad); err == nil {
			t.Errorf("%.20q read as an invite", bad)
		}
	}
}

func TestNearbyNodesFindEachOther(t *testing.T) {
	if testing.Short() || os.Getenv("CI") != "" {
		t.Skip("mDNS needs a network interface that multicasts, which CI runners may not have")
	}
	a, b := open(t, t.TempDir()), open(t, t.TempDir())
	const svc = "_ybtb-test._udp"
	if err := a.Announce(svc); err != nil {
		t.Fatal(err)
	}
	if err := a.Announce(svc); err != nil {
		t.Fatal("announcing again:", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	seen := make(chan struct{})
	var once sync.Once
	go b.Discover(ctx, svc, func(p peer.AddrInfo) {
		if p.ID.String() == a.ID() {
			once.Do(func() { close(seen) })
		}
	})
	select {
	case <-seen:
	case <-ctx.Done():
		t.Fatal("b never found a")
	}
}

// Every protocol between two nodes runs over one connection, so failing to
// reach a protocol the other end does not serve must not drop the others:
// a room's link must outlive a dial to a match its host no longer runs.
func TestAProtocolNotServedLeavesTheOthersAlone(t *testing.T) {
	a, b := pair(t)
	ln := a.Listen("/room/1")
	defer ln.Close()
	echo := make(chan struct{})
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 1)
		for {
			if _, err := io.ReadFull(c, buf); err != nil {
				close(echo)
				return
			}
			if _, err := c.Write(buf); err != nil {
				return
			}
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	room, err := b.Dial(ctx, a.ID(), "/room/1")
	if err != nil {
		t.Fatal(err)
	}
	defer room.Close()
	ping := func() error {
		_ = room.SetDeadline(time.Now().Add(time.Second))
		if _, err := room.Write([]byte{1}); err != nil {
			return err
		}
		_, err := io.ReadFull(room, make([]byte, 1))
		return err
	}
	if err := ping(); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		c, err := b.Dial(ctx, a.ID(), "/match/gone")
		if err == nil {
			c.Close()
			t.Fatal("a protocol nobody serves was reached")
		}
		if !errors.Is(err, ErrNotServed) {
			t.Fatalf("err %v, want ErrNotServed", err)
		}
	}
	if err := ping(); err != nil {
		t.Fatalf("the room's link dropped with the failed dial: %v", err)
	}
}
